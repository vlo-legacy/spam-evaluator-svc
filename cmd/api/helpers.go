package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"runtime/debug"

	"github.com/go-chi/chi/v5"
	"github.com/nyaruka/phonenumbers"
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

func normalizePhoneToE164(raw string) (string, error) {
	log.Println(raw)
	num, err := phonenumbers.Parse(raw, "VN")
	if err != nil {
		return "", err
	}
	if !phonenumbers.IsValidNumber(num) {
		return "", fmt.Errorf("invalid phone number")
	}
	return phonenumbers.Format(num, phonenumbers.E164), nil
}
