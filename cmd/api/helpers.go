package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"runtime/debug"

	"github.com/go-chi/chi/v5"
	"github.com/nyaruka/phonenumbers"
	"github.com/segmentio/kafka-go"
	"gitlab.osdev.cloud/f19/vlo/be/spam-evaluator-svc/internal/consts"
)

func (app *application) background(fn func()) {
	app.wg.Add(1)

	go func() {
		defer app.wg.Done()

		defer func() {
			if err := recover(); err != nil {
				app.logger.Errorw("background goroutine panicked",
					"error", err,
					"stacktrace", string(debug.Stack()),
				)
			}
		}()
		fn()
	}()
}

func (app *application) queueSpamScoreRecompute(phone string) {
	app.background(func() {
		payload := map[string]string{"phone": phone}
		b, _ := json.Marshal(payload)
		err := app.kafkaWriter.WriteMessages(context.Background(), kafka.Message{
			Key:   []byte(phone),
			Value: b,
			Topic: consts.RECOMPUTE_SCORE_TOPIC,
		})
		if err != nil {
			app.logger.Error("failed to queue spam score recompute", "err", err)
		}
	})
}

func (app *application) getNormalizedPhoneFromPath(r *http.Request) (string, error) {
	rawPhone := chi.URLParam(r, "phone")
	if rawPhone == "" {
		return "", errors.New("phone number is required")
	}

	decodedPhone, err := url.PathUnescape(rawPhone)
	if err != nil {
		return "", fmt.Errorf("failed to decode phone number: %w", err)
	}

	normalizedPhone, err := normalizePhoneToE164(decodedPhone)
	if err != nil {
		return "", fmt.Errorf("invalid phone number: %w", err)
	}

	return normalizedPhone, nil
}

func (app *application) getNormalizedPhoneFromQuery(r *http.Request) (string, error) {
	rawPhone := r.URL.Query().Get("phone")
	if rawPhone == "" {
		return "", nil
	}

	decodedPhone, err := url.PathUnescape(rawPhone)
	if err != nil {
		return "", fmt.Errorf("failed to decode phone number: %w", err)
	}

	normalizedPhone, err := normalizePhoneToE164(decodedPhone)
	if err != nil {
		return "", fmt.Errorf("invalid phone number: %w", err)
	}

	return normalizedPhone, nil
}

func normalizePhoneToE164(raw string) (string, error) {
	num, err := phonenumbers.Parse(raw, "VN")
	if err != nil {
		return "", err
	}
	if !phonenumbers.IsValidNumber(num) {
		return "", fmt.Errorf("invalid phone number")
	}
	return phonenumbers.Format(num, phonenumbers.E164), nil
}

func classifyScore(score float64) string {
	switch {
	case score < 0.4:
		return "NORMAL"
	case score < 0.6:
		return "WARNING"
	default:
		return "SPAM"
	}
}
