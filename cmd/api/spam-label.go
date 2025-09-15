package main

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"gitlab.osdev.cloud/f19/vlo/be/spam-evaluator-svc/internal/store"
)

type CreateSpamLabelPayload struct {
	Word     string   `json:"word" validate:"required,max=255"`
	ProbHam  *float64 `json:"prob_ham"`
	ProbSpam *float64 `json:"prob_spam"`
	TfHam    *float64 `json:"tf_ham"`
	TfSpam   *float64 `json:"tf_spam"`
	IdfHam   *float64 `json:"idf_ham"`
	IdfSpam  *float64 `json:"idf_spam"`
}

type UpdateSpamLabelPayload struct {
	ProbHam  *float64 `json:"prob_ham"`
	ProbSpam *float64 `json:"prob_spam"`
	TfHam    *float64 `json:"tf_ham"`
	TfSpam   *float64 `json:"tf_spam"`
	IdfHam   *float64 `json:"idf_ham"`
	IdfSpam  *float64 `json:"idf_spam"`
	Status   *string  `json:"status" validate:"omitempty,oneof=active inactive"`
}

// GetSpamLabel godoc
//
//	@Summary		Get spam label categorizer probability
//	@Description	Retrieve categorizer probability data for a given word
//	@Tags			spamEvaluator
//	@Accept			json
//	@Produce		json
//	@Param			word	query		string	true	"Word to get categorizer probability for"
//	@Success		200		{object}	store.CategorizerProbability
//	@Security		UserIDHeader
//	@Router			/v1/spam-label [get]
func (app *application) getSpamLabelHandler(w http.ResponseWriter, r *http.Request) {
	word := r.URL.Query().Get("word")
	if word == "" {
		app.badRequestResponse(w, r, errors.New("word parameter is required"))
		return
	}

	// Trim and normalize the word
	word = strings.TrimSpace(strings.ToLower(word))
	if word == "" {
		app.badRequestResponse(w, r, errors.New("word parameter cannot be empty"))
		return
	}

	ctx := r.Context()

	probability, err := app.store.CategorizerProbability.GetByWord(ctx, word)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			app.notFoundResponse(w, r, err)
		} else {
			app.internalServerError(w, r, err)
		}
		return
	}

	if err := app.jsonResponse(w, http.StatusOK, probability); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

// CreateSpamLabel godoc
//
//	@Summary		Create spam label
//	@Description	Create a new spam label entry (CMS - moderator only)
//	@Tags			cms
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		CreateSpamLabelPayload	true	"Spam label payload"
//	@Success		201		{object}	store.CategorizerProbability
//	@Security		UserIDHeader
//	@Router			/v1/cms/spam-label [post]
func (app *application) createSpamLabelHandler(w http.ResponseWriter, r *http.Request) {
	var payload CreateSpamLabelPayload
	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if err := Validate.Struct(payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	// Normalize word
	payload.Word = strings.TrimSpace(strings.ToLower(payload.Word))
	if payload.Word == "" {
		app.badRequestResponse(w, r, errors.New("word cannot be empty"))
		return
	}

	userID := getUserIdFromContext(r)
	now := time.Now()

	cp := &store.CategorizerProbability{
		Word:      payload.Word,
		ProbHam:   payload.ProbHam,
		ProbSpam:  payload.ProbSpam,
		TfHam:     payload.TfHam,
		TfSpam:    payload.TfSpam,
		IdfHam:    payload.IdfHam,
		IdfSpam:   payload.IdfSpam,
		Status:    "active",
		CreatedAt: now,
		UpdatedAt: now,
		CreatedBy: &userID,
		UpdatedBy: &userID,
	}

	ctx := r.Context()
	if err := app.store.CategorizerProbability.Create(ctx, cp); err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := app.jsonResponse(w, http.StatusCreated, cp); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

// GetSpamLabelList godoc
//
//	@Summary		Get spam label list
//	@Description	Get paginated list of spam labels (CMS - moderator only)
//	@Tags			cms
//	@Accept			json
//	@Produce		json
//	@Param			page		query	int	false	"Page number"
//	@Param			pageSize	query	int	false	"Page size"
//	@Success		200			{array}	store.CategorizerProbability
//	@Security		UserIDHeader
//	@Router			/v1/cms/spam-label [get]
func (app *application) getSpamLabelListHandler(w http.ResponseWriter, r *http.Request) {
	pg := store.PaginatedQuery{
		PageSize: 20,
		Page:     1,
	}

	var err error
	pg, err = pg.Parse(r)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if err := Validate.Struct(pg); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	ctx := r.Context()
	items, metadata, err := app.store.CategorizerProbability.GetList(ctx, pg)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := app.jsonResponseWithMetadata(w, http.StatusOK, items, metadata); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

// GetSpamLabelByWord godoc
//
//	@Summary		Get spam label by word
//	@Description	Get a specific spam label by word (CMS - moderator only)
//	@Tags			cms
//	@Accept			json
//	@Produce		json
//	@Param			word	path		string	true	"Word to get spam label for"
//	@Success		200		{object}	store.CategorizerProbability
//	@Security		UserIDHeader
//	@Router			/v1/cms/spam-label/word/{word} [get]
func (app *application) getSpamLabelByWordHandler(w http.ResponseWriter, r *http.Request) {
	word := chi.URLParam(r, "word")
	if word == "" {
		app.badRequestResponse(w, r, errors.New("word parameter is required"))
		return
	}

	// Trim and normalize the word
	word = strings.TrimSpace(strings.ToLower(word))
	if word == "" {
		app.badRequestResponse(w, r, errors.New("word parameter cannot be empty"))
		return
	}

	ctx := r.Context()
	cp, err := app.store.CategorizerProbability.GetByWord(ctx, word)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			app.notFoundResponse(w, r, err)
		} else {
			app.internalServerError(w, r, err)
		}
		return
	}

	if err := app.jsonResponse(w, http.StatusOK, cp); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

// UpdateSpamLabel godoc
//
//	@Summary		Update spam label
//	@Description	Update an existing spam label (CMS - moderator only)
//	@Tags			cms
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string					true	"Spam label ID"
//	@Param			payload	body		UpdateSpamLabelPayload	true	"Update payload"
//	@Success		200		{object}	store.CategorizerProbability
//	@Security		UserIDHeader
//	@Router			/v1/cms/spam-label/{id} [put]
func (app *application) updateSpamLabelHandler(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		app.badRequestResponse(w, r, errors.New("id parameter is required"))
		return
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		app.badRequestResponse(w, r, errors.New("invalid id format"))
		return
	}

	var payload UpdateSpamLabelPayload
	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if err := Validate.Struct(payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	ctx := r.Context()

	// Get existing record
	cp, err := app.store.CategorizerProbability.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			app.notFoundResponse(w, r, err)
		} else {
			app.internalServerError(w, r, err)
		}
		return
	}

	// Update fields
	if payload.ProbHam != nil {
		cp.ProbHam = payload.ProbHam
	}
	if payload.ProbSpam != nil {
		cp.ProbSpam = payload.ProbSpam
	}
	if payload.TfHam != nil {
		cp.TfHam = payload.TfHam
	}
	if payload.TfSpam != nil {
		cp.TfSpam = payload.TfSpam
	}
	if payload.IdfHam != nil {
		cp.IdfHam = payload.IdfHam
	}
	if payload.IdfSpam != nil {
		cp.IdfSpam = payload.IdfSpam
	}
	if payload.Status != nil {
		cp.Status = *payload.Status
	}

	userID := getUserIdFromContext(r)
	cp.UpdatedAt = time.Now()
	cp.UpdatedBy = &userID

	if err := app.store.CategorizerProbability.Update(ctx, cp); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			app.notFoundResponse(w, r, err)
		} else {
			app.internalServerError(w, r, err)
		}
		return
	}

	if err := app.jsonResponse(w, http.StatusOK, cp); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

// DeleteSpamLabel godoc
//
//	@Summary		Delete spam label
//	@Description	Soft delete a spam label (CMS - moderator only)
//	@Tags			cms
//	@Accept			json
//	@Produce		json
//	@Param			id	path	string	true	"Categorizer probability ID"
//	@Success		204
//	@Security		UserIDHeader
//	@Router			/v1/cms/spam-label/{id} [delete]
func (app *application) deleteSpamLabelHandler(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		app.badRequestResponse(w, r, errors.New("id parameter is required"))
		return
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		app.badRequestResponse(w, r, errors.New("invalid id format"))
		return
	}

	ctx := r.Context()
	if err := app.store.CategorizerProbability.Delete(ctx, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			app.notFoundResponse(w, r, err)
		} else {
			app.internalServerError(w, r, err)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
