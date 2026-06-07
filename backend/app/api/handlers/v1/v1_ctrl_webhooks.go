package v1

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/hay-kot/httpkit/errchain"
	"github.com/sysadminsmedia/homebox/backend/internal/core/services"
	"github.com/sysadminsmedia/homebox/backend/internal/data/repo"
	"github.com/sysadminsmedia/homebox/backend/internal/sys/validate"
	"github.com/sysadminsmedia/homebox/backend/internal/web/adapters"
)

func (ctrl *V1Controller) validateWebhookURL(url string) error {
	return services.ValidateWebhookURL(url, &ctrl.config.Webhook)
}

// HandleGetUserWebhooks godoc
//
// @Summary Get Webhooks
// @Tags Webhooks
// @Produce json
// @Success 200 {object} []repo.WebhookOut
// @Router /v1/webhooks [GET]
// @Security Bearer
func (ctrl *V1Controller) HandleGetUserWebhooks() errchain.HandlerFunc {
	fn := func(r *http.Request, _ struct{}) ([]repo.WebhookOut, error) {
		user := services.UseUserCtx(r.Context())
		tenant := services.UseTenantCtx(r.Context())
		return ctrl.repo.Webhooks.GetByUser(r.Context(), user.ID, tenant)
	}

	return adapters.Query(fn, http.StatusOK)
}

// HandleCreateWebhook godoc
//
// @Summary Create Webhook
// @Tags Webhooks
// @Produce json
// @Param payload body repo.WebhookCreate true "Webhook Data"
// @Success 201 {object} repo.WebhookOut
// @Router /v1/webhooks [POST]
// @Security Bearer
func (ctrl *V1Controller) HandleCreateWebhook() errchain.HandlerFunc {
	fn := func(r *http.Request, in repo.WebhookCreate) (repo.WebhookOut, error) {
		auth := services.NewContext(r.Context())

		if !repo.ValidateWebhookEvents(in.Events) {
			return repo.WebhookOut{}, validate.NewRequestError(fmt.Errorf("invalid webhook events: must be one of item.created, item.updated, item.deleted"), http.StatusBadRequest)
		}

		if err := ctrl.validateWebhookURL(in.URL); err != nil {
			return repo.WebhookOut{}, validate.NewRequestError(err, http.StatusBadRequest)
		}

		return ctrl.repo.Webhooks.Create(auth, auth.GID, auth.UID, in)
	}

	return adapters.Action(fn, http.StatusCreated)
}

// HandleUpdateWebhook godoc
//
// @Summary Update Webhook
// @Tags Webhooks
// @Param id path string true "Webhook ID"
// @Param payload body repo.WebhookUpdate true "Webhook Data"
// @Success 200 {object} repo.WebhookOut
// @Router /v1/webhooks/{id} [PUT]
// @Security Bearer
func (ctrl *V1Controller) HandleUpdateWebhook() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID, in repo.WebhookUpdate) (repo.WebhookOut, error) {
		auth := services.NewContext(r.Context())

		if in.Events != nil && !repo.ValidateWebhookEvents(in.Events) {
			return repo.WebhookOut{}, validate.NewRequestError(fmt.Errorf("invalid webhook events: must be one of item.created, item.updated, item.deleted"), http.StatusBadRequest)
		}

		if in.URL != nil {
			if err := ctrl.validateWebhookURL(*in.URL); err != nil {
				return repo.WebhookOut{}, validate.NewRequestError(err, http.StatusBadRequest)
			}
		}

		return ctrl.repo.Webhooks.Update(auth, auth.UID, ID, in)
	}

	return adapters.ActionID("id", fn, http.StatusOK)
}

// HandleDeleteWebhook godoc
//
// @Summary Delete a Webhook
// @Tags Webhooks
// @Param id path string true "Webhook ID"
// @Success 204
// @Router /v1/webhooks/{id} [DELETE]
// @Security Bearer
func (ctrl *V1Controller) HandleDeleteWebhook() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID) (any, error) {
		auth := services.NewContext(r.Context())
		return nil, ctrl.repo.Webhooks.Delete(auth, auth.UID, ID)
	}

	return adapters.CommandID("id", fn, http.StatusNoContent)
}

// HandleTestWebhook godoc
//
// @Summary Test Webhook
// @Tags Webhooks
// @Produce json
// @Param url query string true "URL"
// @Success 204
// @Router /v1/webhooks/test [POST]
// @Security Bearer
func (ctrl *V1Controller) HandleTestWebhook() errchain.HandlerFunc {
	type body struct {
		URL string `json:"url" validate:"required,url"`
	}

	fn := func(r *http.Request, in body) (any, error) {
		if err := ctrl.validateWebhookURL(in.URL); err != nil {
			return nil, validate.NewRequestError(err, http.StatusBadRequest)
		}

		ctrl.svc.Webhooks.Test(r.Context(), in.URL)
		return nil, nil
	}

	return adapters.Action(fn, http.StatusNoContent)
}
