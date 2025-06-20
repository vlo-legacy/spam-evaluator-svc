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
		GetByPhoneNumberID(ctx context.Context, phoneNumberID uuid.UUID, pg PaginatedQuery) ([]PhoneReport, Metadata, error)
		GetSuggestNameStatistics(ctx context.Context, phoneNumberID uuid.UUID, pg PaginatedQuery) ([]SuggestNameStat, Metadata, error)
		GetCountByPhoneNumberID(ctx context.Context, phoneNumberID uuid.UUID) (int, error)
	}
	AnnoyanceLevels interface {
		GetIDByCode(ctx context.Context, code string) (uuid.UUID, error)
	}
}

func NewStorage(db *sql.DB) Storage {
	return Storage{
		Users:           &UserStore{db},
		PhoneReports:    &PhoneReportStore{db},
		AnnoyanceLevels: &AnnoyanceLevelStore{db},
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
