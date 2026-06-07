package services

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"github.com/sysadminsmedia/homebox/backend/internal/data/repo"
	"github.com/sysadminsmedia/homebox/backend/internal/sys/config"
)

type WebhookService struct {
	repos     *repo.AllRepos
	config    *config.WebhookConf
	client    *http.Client
	secretKey string
}

func NewWebhookService(repos *repo.AllRepos, cfg *config.WebhookConf, secretKey string) *WebhookService {
	if cfg == nil {
		cfg = &config.WebhookConf{
			Timeout:            10 * time.Second,
			MaxRetries:         3,
			BlockLocalhost:     true,
			BlockLocalNets:     true,
			BlockBogonNets:     true,
			BlockCloudMetadata: true,
		}
	}

	return &WebhookService{
		repos:     repos,
		config:    cfg,
		secretKey: secretKey,
		client: &http.Client{
			Timeout: cfg.Timeout,
		},
	}
}

type WebhookPayload struct {
	Event     string    `json:"event"`
	EntityID  uuid.UUID `json:"entityId"`
	GroupID   uuid.UUID `json:"groupId"`
	Timestamp time.Time `json:"timestamp"`
	Data      any       `json:"data,omitempty"`
}

func (s *WebhookService) Dispatch(ctx context.Context, event string, groupID uuid.UUID, entityID uuid.UUID, data any) {
	log.Debug().Str("event", event).Str("group_id", groupID.String()).Msg("dispatching webhook event")
	webhooks, err := s.repos.Webhooks.GetActiveByGroup(ctx, groupID)
	if err != nil {
		log.Error().Err(err).Str("event", event).Msg("failed to fetch webhooks for dispatch")
		return
	}

	for _, wh := range webhooks {
		if !matchesEvent(wh.Events, event) {
			continue
		}

		payload := WebhookPayload{
			Event:     event,
			EntityID:  entityID,
			GroupID:   groupID,
			Timestamp: time.Now().UTC(),
			Data:      data,
		}

		go s.deliver(wh, payload)
	}
}

func matchesEvent(hookEvents []string, event string) bool {
	for _, e := range hookEvents {
		if e == event {
			return true
		}
	}
	return false
}

func (s *WebhookService) deliver(wh repo.WebhookOut, payload WebhookPayload) {
	body, err := json.Marshal(payload)
	if err != nil {
		log.Error().Err(err).Str("webhook_id", wh.ID.String()).Interface("payload", payload).Msg("failed to marshal webhook payload")
		return
	}

	secret := wh.Secret
	if secret == "" {
		secret = s.secretKey
	}

	sig := computeHMAC(body, secret)

	for attempt := 0; attempt <= s.config.MaxRetries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(attempt*attempt) * time.Second
			log.Warn().
				Int("attempt", attempt).
				Dur("backoff", backoff).
				Str("webhook_id", wh.ID.String()).
				Str("url", wh.URL).
				Msg("retrying webhook delivery")
			time.Sleep(backoff)
		}

		req, err := http.NewRequest(http.MethodPost, wh.URL, bytes.NewReader(body))
		if err != nil {
			log.Error().Err(err).Str("webhook_id", wh.ID.String()).Str("url", wh.URL).Msg("failed to create webhook request")
			return
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Homebox-Signature", sig)
		req.Header.Set("X-Homebox-Event", payload.Event)
		req.Header.Set("X-Homebox-Delivery-ID", uuid.New().String())

		resp, err := s.client.Do(req)
		if err != nil {
			log.Warn().Err(err).
				Int("attempt", attempt).
				Str("webhook_id", wh.ID.String()).
				Str("url", wh.URL).
				Msg("webhook delivery failed")
			continue
		}

		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			log.Info().
				Int("status", resp.StatusCode).
				Str("webhook_id", wh.ID.String()).
				Str("url", wh.URL).
				Str("event", payload.Event).
				Msg("webhook delivered successfully")
			return
		}

		log.Warn().
			Int("status", resp.StatusCode).
			Int("attempt", attempt).
			Str("webhook_id", wh.ID.String()).
			Str("url", wh.URL).
			Msg("webhook returned non-2xx status")
	}

	log.Error().
		Int("max_retries", s.config.MaxRetries).
		Str("webhook_id", wh.ID.String()).
		Str("url", wh.URL).
		Msg("webhook delivery exhausted retries")
}

func computeHMAC(body []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

func ValidateWebhookURL(rawURL string, cfg *config.WebhookConf) error {
	if cfg == nil {
		return fmt.Errorf("webhook configuration is nil, cannot validate URL")
	}

	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid webhook URL: %w", err)
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("webhook URL must use http or https scheme")
	}

	host := parsedURL.Hostname()
	if host == "" {
		return fmt.Errorf("no hostname found in URL")
	}

	ips, err := net.LookupIP(host)
	if err != nil {
		return fmt.Errorf("failed to resolve hostname: %w", err)
	}

	if len(ips) == 0 {
		return fmt.Errorf("hostname did not resolve to any IP addresses")
	}

	for _, ip := range ips {
		if cfg.BlockLocalhost && ip.IsLoopback() {
			return fmt.Errorf("localhost addresses are blocked for webhooks")
		}
		if cfg.BlockLocalNets && ip.IsPrivate() {
			return fmt.Errorf("private network addresses are blocked for webhooks")
		}
		if cfg.BlockBogonNets && !ip.IsLoopback() && isBogonIP(ip) {
			return fmt.Errorf("bogon/reserved network addresses are blocked for webhooks")
		}
		if cfg.BlockCloudMetadata && !ip.IsLoopback() && isCloudMetadataIP(ip) {
			return fmt.Errorf("cloud metadata endpoints are blocked for webhooks")
		}
	}

	return nil
}

func isBogonIP(ip net.IP) bool {
	bogonCIDRs := []string{
		"0.0.0.0/8",
		"100.64.0.0/10",
		"169.254.0.0/16",
		"192.0.0.0/24",
		"192.0.2.0/24",
		"198.18.0.0/15",
		"198.51.100.0/24",
		"203.0.113.0/24",
		"224.0.0.0/4",
		"240.0.0.0/4",
		"255.255.255.255/32",
		"::/128",
		"::1/128",
		"::ffff:0:0/96",
		"100::/64",
		"2001::/32",
		"2001:10::/28",
		"2001:db8::/32",
		"fc00::/7",
		"fe80::/10",
		"ff00::/8",
	}

	for _, cidr := range bogonCIDRs {
		_, ipNet, err := net.ParseCIDR(cidr)
		if err != nil {
			continue
		}
		if ipNet.Contains(ip) {
			return true
		}
	}
	return false
}

func (s *WebhookService) Test(ctx context.Context, url string) error {
	payload := WebhookPayload{
		Event:     "item.created",
		EntityID:  uuid.Nil,
		GroupID:   uuid.Nil,
		Timestamp: time.Now().UTC(),
		Data: map[string]string{
			"id":   uuid.Nil.String(),
			"name": "Test Event",
		},
	}

	wh := repo.WebhookOut{
		URL:    url,
		Secret: s.secretKey,
	}

	s.deliver(wh, payload)
	return nil
}

func isCloudMetadataIP(ip net.IP) bool {
	metadataCIDRs := []string{
		"169.254.169.254/32",
		"169.254.169.253/32",
		"fd00:ec2::254/128",
	}

	for _, cidr := range metadataCIDRs {
		_, ipNet, err := net.ParseCIDR(cidr)
		if err != nil {
			continue
		}
		if ipNet.Contains(ip) {
			return true
		}
	}
	return false
}
