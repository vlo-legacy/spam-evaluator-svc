package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrDuplicateNotSpamFeedback = errors.New("positive feedback for this phone number already exists")
)

type PhoneNotSpamFeedback struct {
	ID          uuid.UUID `json:"id"`
	Phone       string    `json:"phone"`
	Reason      string    `json:"reason"`
	Description string    `json:"description"`
	UserID      uuid.UUID `json:"user_id"`
	CreatedAt   time.Time `json:"created_at"`
}

type PhoneNotSpamFeedbackStore struct {
	db *sql.DB
}

func (s *PhoneNotSpamFeedbackStore) Create(ctx context.Context, feedback *PhoneNotSpamFeedback) error {
	query := `
		INSERT INTO phone_not_spam_feedback (
			id,
			phone,
			reason,
			description,
			reporter_user_id
		) VALUES ($1, $2, $3, $4, $5)
		RETURNING created_at
	`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	feedback.ID = uuid.New()

	err := s.db.QueryRowContext(
		ctx,
		query,
		feedback.ID,
		feedback.Phone,
		feedback.Reason,
		feedback.Description,
		feedback.UserID,
	).Scan(&feedback.CreatedAt)

	if err != nil {
		switch {
		case strings.Contains(err.Error(), `duplicate key value violates unique constraint "phone_not_spam_feedback_unique"`):
			return ErrDuplicateNotSpamFeedback
		default:
			return err
		}
	}

	return nil
}
