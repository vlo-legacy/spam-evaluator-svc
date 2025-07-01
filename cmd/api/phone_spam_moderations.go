package main

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"gitlab.osdev.cloud/f19/vlo/be/spam-evaluator-svc/internal/store"
)

type CreateModerationPayload struct {
	Label string  `json:"label" validate:"required,oneof=spam not_spam"`
	Note  *string `json:"note,omitempty" validate:"omitempty,max=1000"`
}

// SubmitManualModeration godoc
//
//	@Summary		Submit a manual moderation decision
//	@Description	Manually mark a phone number as spam or not spam (moderator only)
//	@Tags			moderation
//	@Accept			json
//	@Produce		json
//	@Param			phone	path		string					true	"Phone Number"
//	@Param			payload	body		CreateModerationPayload	true	"Moderation decision payload"
//	@Success		201		{object}	any
//	@Failure		400		{object}	error
//	@Failure		401		{object}	error
//	@Failure		403		{object}	error
//	@Failure		500		{object}	error
//	@Security		UserIDHeader
//	@Router			/v1/phone-numbers/{phone}/moderations [post]
func (app *application) submitManualModerationHandler(w http.ResponseWriter, r *http.Request) {
	phone, err := app.getNormalizedPhoneFromPath(r)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	var payload CreateModerationPayload
	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if err := Validate.Struct(payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	userID := getUserIdFromContext(r)
	ctx := r.Context()

	moderation := &store.SpamModeration{
		ID:          uuid.New(),
		Phone:       phone,
		Label:       payload.Label,
		Note:        payload.Note,
		ModeratorID: userID,
		CreatedAt:   time.Now(),
	}

	if err := app.store.SpamModerations.Create(ctx, moderation); err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := app.jsonResponse(w, http.StatusCreated, moderation); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}
