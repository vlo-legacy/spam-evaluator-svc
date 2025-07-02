package main

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"gitlab.osdev.cloud/f19/vlo/be/spam-evaluator-svc/internal/store"
)

type SubmitNotSpamFeedbackPayload struct {
	Reason      string `json:"reason" validate:"required,oneof=changed_owner legit_service misunderstanding"`
	Description string `json:"description" validate:"max=1000"`
}

// SubmitNotSpamFeedback godoc
//
//	@Summary		Submit not-spam feedback
//	@Description	Mark a phone number as not spam with reason and details
//	@Tags			notSpamFeedBack
//	@Accept			json
//	@Produce		json
//	@Param			phone	path		string							true	"Phone Number"
//	@Param			payload	body		SubmitNotSpamFeedbackPayload	true	"Not spam feedback payload"
//	@Success		201		{object}	store.PhoneNotSpamFeedback
//	@Failure		400		{object}	error
//	@Failure		401		{object}	error
//	@Failure		500		{object}	error
//	@Security		UserIDHeader
//	@Router			/v1/phone-numbers/{phone}/not-spam-feedback [post]
func (app *application) submitNotSpamFeedbackHandler(w http.ResponseWriter, r *http.Request) {
	phone, err := app.getNormalizedPhoneFromPath(r)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	var payload SubmitNotSpamFeedbackPayload
	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if err := Validate.Struct(payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	userID := getUserIdFromContext(r)

	feedback := &store.PhoneNotSpamFeedback{
		ID:          uuid.New(),
		Phone:       phone,
		Reason:      payload.Reason,
		Description: payload.Description,
		UserID:      userID,
	}

	ctx := r.Context()
	if err := app.store.PhoneNotSpamFeedbacks.Create(ctx, feedback); err != nil {
		switch {
		case errors.Is(err, store.ErrDuplicateNotSpamFeedback):
			app.badRequestResponse(w, r, err)
		default:
			app.internalServerError(w, r, err)
		}
		return
	}

	if err := app.jsonResponse(w, http.StatusCreated, feedback); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}
