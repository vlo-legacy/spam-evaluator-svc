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
	return withTx(s.db, ctx, func(tx *sql.Tx) error {
		insertModerationQuery := `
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

		if moderation.ID == uuid.Nil {
			moderation.ID = uuid.New()
		}
		if moderation.CreatedAt.IsZero() {
			moderation.CreatedAt = time.Now()
		}

		err := tx.QueryRowContext(
			ctx,
			insertModerationQuery,
			moderation.ID,
			moderation.Phone,
			moderation.Label,
			moderation.Note,
			moderation.ModeratorID,
			moderation.CreatedAt,
		).Scan(&moderation.CreatedAt)

		if err != nil {
			return err
		}

		upsertLatestQuery := `
			INSERT INTO latest_phone_spam_label (
				phone,
				label,
				note,
				moderator_id,
				created_at
			) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (phone) DO UPDATE
			SET label = EXCLUDED.label,
			    note = EXCLUDED.note,
			    moderator_id = EXCLUDED.moderator_id,
			    created_at = EXCLUDED.created_at
		`

		_, err = tx.ExecContext(
			ctx,
			upsertLatestQuery,
			moderation.Phone,
			moderation.Label,
			moderation.Note,
			moderation.ModeratorID,
			moderation.CreatedAt,
		)

		return err
	})
}

func (s *SpamModerationStore) GetLatestLabelByPhone(ctx context.Context, phone string) (*SpamModeration, error) {
	query := `
		SELECT 
			phone,
			label,
			note,
			moderator_id,
			created_at
		FROM latest_phone_spam_label
		WHERE phone = $1
	`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	var moderation SpamModeration
	err := s.db.QueryRowContext(ctx, query, phone).Scan(
		&moderation.Phone,
		&moderation.Label,
		&moderation.Note,
		&moderation.ModeratorID,
		&moderation.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return &moderation, nil
}

func (s *SpamModerationStore) Exists(ctx context.Context, phone string) (bool, error) {
	const query = `
		SELECT 1 FROM latest_phone_spam_label WHERE phone = $1
	`

	var exists int
	err := s.db.QueryRowContext(ctx, query, phone).Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
