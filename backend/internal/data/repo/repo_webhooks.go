package repo

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/webhook"
)

type WebhookRepository struct {
	db     *ent.Client
	mapper MapFunc[*ent.Webhook, WebhookOut]
}

func NewWebhookRepository(db *ent.Client) *WebhookRepository {
	return &WebhookRepository{
		db: db,
		mapper: func(w *ent.Webhook) WebhookOut {
			return WebhookOut{
				ID:        w.ID,
				UserID:    w.UserID,
				GroupID:   w.GroupID,
				CreatedAt: w.CreatedAt,
				UpdatedAt: w.UpdatedAt,

				Name:     w.Name,
				URL:      w.URL,
				Events:   w.Events,
				IsActive: w.IsActive,
				Secret:   w.Secret,
			}
		},
	}
}

type (
	WebhookCreate struct {
		Name   string   `json:"name" validate:"required,min=1,max=255"`
		URL    string   `json:"url" validate:"required,url"`
		Events []string `json:"events" validate:"required,min=1"`
		Secret string   `json:"secret" validate:"omitempty,max=255"`
	}

	WebhookUpdate struct {
		Name     *string  `json:"name" validate:"omitempty,min=1,max=255"`
		URL      *string  `json:"url" validate:"omitempty,url"`
		Events   []string `json:"events" validate:"omitempty,min=1"`
		IsActive *bool    `json:"isActive"`
		Secret   *string  `json:"secret" validate:"omitempty,max=255"`
	}

	WebhookOut struct {
		ID        uuid.UUID `json:"id"`
		UserID    uuid.UUID `json:"userId"`
		GroupID   uuid.UUID `json:"groupId"`
		CreatedAt time.Time `json:"createdAt"`
		UpdatedAt time.Time `json:"updatedAt"`

		Name     string   `json:"name"`
		URL      string   `json:"url"`
		Events   []string `json:"events"`
		IsActive bool     `json:"isActive"`
		Secret   string   `json:"secret,omitempty"`
	}
)

var ValidWebhookEvents = map[string]bool{
	"item.created": true,
	"item.updated": true,
	"item.deleted": true,
}

func ValidateWebhookEvents(events []string) bool {
	for _, e := range events {
		if !ValidWebhookEvents[e] {
			return false
		}
	}
	return true
}

func (r *WebhookRepository) GetByUser(ctx context.Context, userID uuid.UUID, groupID uuid.UUID) ([]WebhookOut, error) {
	webhooks, err := r.db.Webhook.Query().
		Where(webhook.UserID(userID), webhook.GroupID(groupID)).
		Order(ent.Asc(webhook.FieldName)).
		All(ctx)

	return r.mapper.MapEachErr(webhooks, err)
}

func (r *WebhookRepository) GetByGroup(ctx context.Context, groupID uuid.UUID) ([]WebhookOut, error) {
	webhooks, err := r.db.Webhook.Query().
		Where(webhook.GroupID(groupID)).
		Order(ent.Asc(webhook.FieldName)).
		All(ctx)

	return r.mapper.MapEachErr(webhooks, err)
}

func (r *WebhookRepository) GetActiveByGroup(ctx context.Context, groupID uuid.UUID) ([]WebhookOut, error) {
	webhooks, err := r.db.Webhook.Query().
		Where(webhook.GroupID(groupID), webhook.IsActive(true)).
		Order(ent.Asc(webhook.FieldName)).
		All(ctx)

	return r.mapper.MapEachErr(webhooks, err)
}

func (r *WebhookRepository) Create(ctx context.Context, groupID, userID uuid.UUID, input WebhookCreate) (WebhookOut, error) {
	q := r.db.Webhook.
		Create().
		SetGroupID(groupID).
		SetUserID(userID).
		SetName(input.Name).
		SetURL(input.URL).
		SetEvents(input.Events).
		SetIsActive(true)

	if input.Secret != "" {
		q.SetSecret(input.Secret)
	}

	w, err := q.Save(ctx)

	return r.mapper.MapErr(w, err)
}

func (r *WebhookRepository) Update(ctx context.Context, userID uuid.UUID, id uuid.UUID, input WebhookUpdate) (WebhookOut, error) {
	owned, err := r.db.Webhook.Query().Where(webhook.ID(id), webhook.UserID(userID)).Exist(ctx)
	if err != nil {
		return WebhookOut{}, err
	}
	if !owned {
		return WebhookOut{}, &ent.NotFoundError{}
	}

	q := r.db.Webhook.UpdateOneID(id)

	if input.Name != nil {
		q.SetName(*input.Name)
	}
	if input.URL != nil {
		q.SetURL(*input.URL)
	}
	if input.Events != nil {
		q.SetEvents(input.Events)
	}
	if input.IsActive != nil {
		q.SetIsActive(*input.IsActive)
	}
	if input.Secret != nil {
		q.SetSecret(*input.Secret)
	}

	updated, err := q.Save(ctx)

	return r.mapper.MapErr(updated, err)
}

func (r *WebhookRepository) Delete(ctx context.Context, userID uuid.UUID, id uuid.UUID) error {
	_, err := r.db.Webhook.Delete().Where(webhook.UserID(userID), webhook.ID(id)).Exec(ctx)
	return err
}
