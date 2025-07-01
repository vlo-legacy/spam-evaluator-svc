package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type SpamModeration struct {
	ID          uuid.UUID `json:"id"`
	Phone       string    `json:"phone"`
	Label       string    `json:"label"`
	Note        *string   `json:"note,omitempty"`
	ModeratorID uuid.UUID `json:"moderatorId"`
	CreatedAt   time.Time `json:"createdAt"`
}

type SpamModerationStore struct {
	db *sql.DB
}

func (s *SpamModerationStore) Create(ctx context.Context, moderation *SpamModeration) error {
	query := `
		INSERT INTO phone_spam_moderations (
			id,
			phone,
			label,
			note,
			moderator_id,
			created_at
		) VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING created_at
	`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	if moderation.ID == uuid.Nil {
		moderation.ID = uuid.New()
	}

	err := s.db.QueryRowContext(
		ctx,
		query,
		moderation.ID,
		moderation.Phone,
		moderation.Label,
		moderation.Note,
		moderation.ModeratorID,
		moderation.CreatedAt,
	).Scan(&moderation.CreatedAt)

	return err
}
