package main

import (
	"context"
	"encoding/json"
	"errors"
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

	search := &store.PhoneSearch{
		ID:             uuid.New(),
		Phone:          event.Phone,
		SearcherUserID: uuid.MustParse(event.UserId),
		SearchedAt:     event.Timestamp,
		SearchType:     event.SearchType,
	}

	if err := app.store.PhoneSearches.Create(ctx, search); err != nil {
		switch {
		case errors.Is(err, store.ErrDuplicateSearch):
			return nil
		default:
			return fmt.Errorf("failed to store phone search: %w", err)
		}
	}

	if event.SearchType == "manual" {
		app.enqueueRecomputeSummary(event.Phone)
	}

	app.logger.Infof("Phone search recorded: %+v", search)
	return nil
}

func (app *application) handleRecomputeSummaryMessage(ctx context.Context, m kafka.Message) error {
	var payload struct {
		Phone string `json:"phone" validate:"required,e164"`
	}

	if err := json.Unmarshal(m.Value, &payload); err != nil {
		return fmt.Errorf("invalid recompute event: %w", err)
	}

	if err := Validate.Struct(payload); err != nil {
		return fmt.Errorf("recompute event validation failed: %w", err)
	}

	summary, err := app.store.PhoneSpamSummary.RecomputeAndUpsert(ctx, payload.Phone)
	if err != nil {
		return fmt.Errorf("failed to recompute summary for phone %s: %w", payload.Phone, err)
	}

	app.logger.Infof("Recomputed spam summary for %s: %+v", payload.Phone, summary)
	return nil
}
