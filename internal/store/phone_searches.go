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
	ErrDuplicateSearch = errors.New("a search for this phone/user/timestamp already exists")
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
		INSERT INTO phone_searches (
			id,
			phone,
			searcher_user_id,
			searched_at,
			search_type
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	if search.ID == uuid.Nil {
		search.ID = uuid.New()
	}

	var insertedID uuid.UUID
	err := s.db.QueryRowContext(
		ctx,
		query,
		search.ID,
		search.Phone,
		search.SearcherUserID,
		search.SearchedAt,
		search.SearchType,
	).Scan(&insertedID)

	if err != nil {
		switch {
		case strings.Contains(err.Error(), `duplicate key value violates unique constraint "phone_searches_unique"`):
			return ErrDuplicateSearch
		default:
			return err
		}
	}

	return nil
}
