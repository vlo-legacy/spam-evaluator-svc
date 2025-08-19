package main

import (
	"errors"
	"fmt"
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
	// First try to parse as a regular phone number
	num, err := phonenumbers.Parse(raw, "VN")
	if err == nil && phonenumbers.IsValidNumber(num) {
		return phonenumbers.Format(num, phonenumbers.E164), nil
	}

	// If standard parsing fails, check if it's a local number we want to allow
	// Allow numbers like "1221", "19001081", etc.
	if isAllowedLocalNumber(raw) {
		// For local numbers starting with 0, add +84 prefix
		// For other local numbers like "1221", keep them as-is
		if len(raw) >= 4 && len(raw) <= 10 {
			if raw[0] == '0' {
				return "+84" + raw[1:], nil
			}
			return raw, nil
		}
	}

	return "", fmt.Errorf("invalid phone number")
}

func isAllowedLocalNumber(raw string) bool {
	// Check if the input is a valid local number pattern
	// Allow 4-10 digit numbers that start with common local prefixes
	if len(raw) < 4 || len(raw) > 10 {
		return false
	}

	// Check if it's all digits
	for _, char := range raw {
		if char < '0' || char > '9' {
			return false
		}
	}

	// Allow specific patterns like emergency numbers, service numbers, etc.
	// This can be expanded based on your specific requirements
	return true
}
