package main

import (
	"context"
	"net/http"

	"gitlab.osdev.cloud/f19/vlo/be/spam-evaluator-svc/internal/store"

	"github.com/google/uuid"
)

func (app *application) UserContextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("X-Identity-Id")
		userId, err := uuid.Parse(authHeader)
		if err != nil {
			app.unauthorizedErrorResponse(w, r, err)
			return
		}

		ctx := r.Context()

		ctx = context.WithValue(ctx, userIdCtx, userId)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (app *application) getUser(ctx context.Context, userID uuid.UUID) (*store.User, error) {
	return app.store.Users.GetByID(ctx, userID)
}
