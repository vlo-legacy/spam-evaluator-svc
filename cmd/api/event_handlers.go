package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
	"gitlab.osdev.cloud/f19/vlo/be/spam-evaluator-svc/internal/consts"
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

		dedupKey := fmt.Sprintf("recompute:search:%s", event.Phone)
		ttl := 5 * time.Minute

		set, err := app.redisClient.SetNX(ctx, dedupKey, 1, ttl).Result()
		if err != nil {
			app.logger.Errorw("failed redis dedup for recompute", "phone", event.Phone, "err", err)
		} else if set {
			app.queueSpamScoreRecompute(event.Phone)
		}

		app.logger.Infof("Phone search recorded: %+v", search)
		return nil
	}

	// For call (auto search)
	if err := app.store.CallVolume.AddCall(ctx, event.Phone, event.Timestamp); err != nil {
		return fmt.Errorf("failed to add call: %w", err)
	}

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

	prevScore, err := app.store.PhoneSpamScore.GetByPhoneNumber(ctx, payload.Phone)
	if err != nil {
		return fmt.Errorf("get previous score failed: %w", err)
	}
	prevClass := classifyScore(prevScore.Score)

	score, err := app.store.PhoneSpamScore.RecomputeAndUpsert(ctx, payload.Phone)
	if err != nil {
		return fmt.Errorf("failed to recompute score for phone %s: %w", payload.Phone, err)
	}
	newClass := classifyScore(score.Score)

	if prevClass != newClass {
		evt := map[string]any{
			"phoneNumber":    score.Phone,
			"spamScore":      score.Score,
			"classification": newClass,
			"updatedAt":      score.UpdatedAt,
		}
		b, _ := json.Marshal(evt)

		err := app.kafkaWriter.WriteMessages(ctx, kafka.Message{
			Key:   []byte(score.Phone),
			Value: b,
			Topic: consts.PHONE_CLASSIFICATION_CHANGED_TOPIC,
		})
		if err != nil {
			app.logger.Errorw("failed to emit classification change", "err", err)
		} else {
			app.logger.Infow("classification changed", "phone", score.Phone, "from", prevClass, "to", newClass)
		}
	}

	app.logger.Infof("Recomputed spam score for %s: %+v", payload.Phone, score)
	return nil
}
