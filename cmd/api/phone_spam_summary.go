package main

import (
	"errors"
	"net/http"

	"gitlab.osdev.cloud/f19/vlo/be/spam-evaluator-svc/internal/store"
)

// GetPhoneSpamSummary godoc
//
//	@Summary		Get phone spam statistics
//	@Description	Retrieve spam-related statistics for a given phone number
//	@Tags			PhoneSpamSummary
//	@Accept			json
//	@Produce		json
//	@Param			phone	path		string	true	"Phone Number"
//	@Success		200		{object}	store.PhoneSpamSummary
//	@Failure		400		{object}	error
//	@Failure		404		{object}	error
//	@Failure		500		{object}	error
//	@Security		UserIDHeader
//	@Router			/v1/phone-numbers/{phone}/spam-summary [get]
func (app *application) getPhoneSpamSummaryHandler(w http.ResponseWriter, r *http.Request) {
	phone, err := app.getNormalizedPhoneFromPath(r)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	ctx := r.Context()

	stats, err := app.store.PhoneSpamSummary.GetByPhoneNumber(ctx, phone)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			app.notFoundResponse(w, r, err)
		} else {
			app.internalServerError(w, r, err)
		}
		return
	}

	if err := app.jsonResponse(w, http.StatusOK, stats); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

// RecomputePhoneSpamSummary godoc
//
//	@Summary		Recompute spam statistics for a phone number
//	@Description	Admin/moderator-triggered recomputation of spam statistics based on phone reports and phone searches.
//	@Tags			PhoneSpamSummary
//	@Accept			json
//	@Produce		json
//	@Param			phone	path		string	true	"Phone Number"
//	@Success		200		{object}	store.PhoneSpamSummary
//	@Failure		400		{object}	error
//	@Failure		403		{object}	error
//	@Failure		500		{object}	error
//	@Security		UserIDHeader
//	@Router			/v1/phone-numbers/{phone}/spam-summary [put]
func (app *application) recomputePhoneSpamSummaryHandler(w http.ResponseWriter, r *http.Request) {
	phone, err := app.getNormalizedPhoneFromPath(r)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	ctx := r.Context()

	stats, err := app.store.PhoneSpamSummary.RecomputeAndUpsert(ctx, phone)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := app.jsonResponse(w, http.StatusOK, stats); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}
