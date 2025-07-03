package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type Call struct {
	ID              uuid.UUID `json:"id"`
	CallerPhone     string    `json:"caller_phone"`
	RecipientUserID uuid.UUID `json:"recipient_user_id"`
	CallTime        time.Time `json:"call_time"`
}

type CallStore struct {
	db *sql.DB
}

func (s *CallStore) Create(ctx context.Context, call *Call) error {
	query := `
		INSERT INTO calls (
			id,
			caller_phone,
			recipient_user_id,
			call_time
		) VALUES ($1, $2, $3, $4)
	`
	_, err := s.db.ExecContext(ctx, query, call.ID, call.CallerPhone, call.RecipientUserID, call.CallTime)
	return err
}
