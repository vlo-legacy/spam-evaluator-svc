package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound          = errors.New("resource not found")
	ErrConflict          = errors.New("resource already exists")
	QueryTimeoutDuration = time.Second * 5
)

type Storage struct {
	Users interface {
		GetByID(context.Context, uuid.UUID) (*User, error)
	}
	PhoneReports interface {
		Create(context.Context, *PhoneReport) error
		GetByPhoneNumber(ctx context.Context, phoneNumber string, pg PaginatedQuery) ([]PhoneReport, Metadata, error)
		GetSuggestNameStatistics(ctx context.Context, phoneNumber string, pg PaginatedQuery) ([]SuggestNameStat, Metadata, error)
		GetCountByPhoneNumber(ctx context.Context, phoneNumber string) (int, error)
	}
	AnnoyanceLevels interface {
		GetIDByCode(ctx context.Context, code string) (uuid.UUID, error)
	}
	PhoneSearches interface {
		Create(context.Context, *PhoneSearch) error
	}
}

func NewStorage(db *sql.DB) Storage {
	return Storage{
		Users:           &UserStore{db},
		PhoneReports:    &PhoneReportStore{db},
		AnnoyanceLevels: &AnnoyanceLevelStore{db},
		PhoneSearches:   &PhoneSearchStore{db},
	}
}

func withTx(db *sql.DB, ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}

	return tx.Commit()
}
