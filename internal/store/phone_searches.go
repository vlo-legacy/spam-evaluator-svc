package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type PhoneSearch struct {
	ID             uuid.UUID `json:"id"`
	Phone          string    `json:"phone"`
	SearcherUserID uuid.UUID `json:"searcher_user_id"`
	SearchedAt     time.Time `json:"searched_at"`
	SearchType     string    `json:"search_type"`
}

type PhoneSearchStore struct {
	db *sql.DB
}

func (s *PhoneSearchStore) Create(ctx context.Context, search *PhoneSearch) error {
	query := `
		INSERT INTO phone_searches (id, phone, searcher_user_id, searched_at, search_type)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT ON CONSTRAINT phone_searches_unique DO NOTHING;
	`

	if search.ID == uuid.Nil {
		search.ID = uuid.New()
	}

	_, err := s.db.ExecContext(ctx, query,
		search.ID,
		search.Phone,
		search.SearcherUserID,
		search.SearchedAt,
		search.SearchType,
	)
	return err
}
