package main

import (
	"errors"
	"net/http"

	"gitlab.osdev.cloud/f19/vlo/be/spam-evaluator-svc/internal/store"
)

// GetPhoneSpamScore godoc
//
//	@Summary		Get phone spam score
//	@Description	Retrieve the computed spam score (0 to 1) for a given phone number (CMS - moderator only)
//	@Tags			cms
//	@Accept			json
//	@Produce		json
//	@Param			phone	path		string	true	"Phone number in E.164 format"
//	@Success		200		{object}	store.PhoneSpamScore
//	@Security		UserIDHeader
//	@Router			/v1/cms/phone-numbers/{phone}/spam-score [get]
func (app *application) getPhoneSpamScoreHandler(w http.ResponseWriter, r *http.Request) {
	phone, err := app.getNormalizedPhoneFromPath(r)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	ctx := r.Context()

	stats, err := app.store.PhoneSpamScore.GetByPhoneNumber(ctx, phone)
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

// RecomputePhoneSpamScore godoc
//
//	@Summary		Recompute phone spam score
//	@Description	Manually trigger recomputation of the spam score (0 to 1) for a phone number based on recent reports, searches, calls, and feedback (CMS - moderator only)
//	@Tags			cms
//	@Accept			json
//	@Produce		json
//	@Param			phone	path		string	true	"Phone number in E.164 format"
//	@Success		200		{object}	store.PhoneSpamScore
//	@Security		UserIDHeader
//	@Router			/v1/cms/phone-numbers/{phone}/spam-score [put]
func (app *application) recomputePhoneSpamScoreHandler(w http.ResponseWriter, r *http.Request) {
	phone, err := app.getNormalizedPhoneFromPath(r)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	ctx := r.Context()

	stats, err := app.store.PhoneSpamScore.RecomputeAndUpsert(ctx, phone)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := app.jsonResponse(w, http.StatusOK, stats); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}
