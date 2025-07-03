package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
	"gitlab.osdev.cloud/f19/vlo/be/spam-evaluator-svc/internal/store"
)

type PhoneSearchEvent struct {
	Phone      string    `json:"phone" validate:"required,e164"`
	UserId     string    `json:"userId" validate:"required,uuid4"`
	Timestamp  time.Time `json:"timestamp" validate:"required"`
	SearchType string    `json:"searchType" validate:"required,oneof=manual auto"`
}

func (app *application) handlePhoneSearchMessage(ctx context.Context, m kafka.Message) error {
	var event PhoneSearchEvent
	if err := json.Unmarshal(m.Value, &event); err != nil {
		return fmt.Errorf("invalid phone search event: %w", err)
	}

	if err := Validate.Struct(event); err != nil {
		return fmt.Errorf("phone search event validation failed: %w", err)
	}

	// For manual search
	if event.SearchType == "manual" {
		search := &store.PhoneSearch{
			ID:             uuid.New(),
			Phone:          event.Phone,
			SearcherUserID: uuid.MustParse(event.UserId),
			SearchedAt:     event.Timestamp,
		}

		if err := app.store.PhoneSearches.Upsert(ctx, search); err != nil {
			return fmt.Errorf("failed to store phone search: %w", err)
		}

		app.queueSpamScoreRecompute(event.Phone)

		app.logger.Infof("Phone search recorded: %+v", search)
		return nil
	}

	// For call (auto search)
	call := &store.Call{
		ID:              uuid.New(),
		CallerPhone:     event.Phone,
		RecipientUserID: uuid.MustParse(event.UserId),
		CallTime:        event.Timestamp,
	}

	if err := app.store.Calls.Create(ctx, call); err != nil {
		return fmt.Errorf("failed to store call: %w", err)
	}

	app.queueSpamScoreRecompute(event.Phone)

	app.logger.Infof("Call recorded: %+v", call)
	return nil
}

func (app *application) handleRecomputeScoreMessage(ctx context.Context, m kafka.Message) error {
	var payload struct {
		Phone string `json:"phone" validate:"required,e164"`
	}

	if err := json.Unmarshal(m.Value, &payload); err != nil {
		return fmt.Errorf("invalid recompute event: %w", err)
	}

	if err := Validate.Struct(payload); err != nil {
		return fmt.Errorf("recompute event validation failed: %w", err)
	}

	score, err := app.store.PhoneSpamScore.RecomputeAndUpsert(ctx, payload.Phone)
	if err != nil {
		return fmt.Errorf("failed to recompute score for phone %s: %w", payload.Phone, err)
	}

	app.logger.Infof("Recomputed spam score for %s: %+v", payload.Phone, score)
	return nil
}
