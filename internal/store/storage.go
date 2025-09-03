package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"gitlab.osdev.cloud/f19/vlo/be/spam-evaluator-svc/internal/env"
)

var (
	ErrNotFound          = errors.New("resource not found")
	ErrConflict          = errors.New("resource already exists")
	QueryTimeoutDuration = time.Duration(env.GetInt("QUERY_TIMEOUT_DURATION", 10000)) * time.Millisecond
)

type Storage struct {
	Users interface {
		GetByID(context.Context, uuid.UUID) (*User, error)
	}
	PhoneReports interface {
		Create(context.Context, *PhoneReport) error
		GetByPhoneNumber(ctx context.Context, phoneNumber string, pg PaginatedQuery) ([]PhoneReport, Metadata, error)
		GetByPhoneAndUser(ctx context.Context, phoneNumber string, userID uuid.UUID) (*PhoneReport, error)
		GetSuggestNameStatistics(ctx context.Context, phoneNumber string, pg PaginatedQuery) ([]SuggestNameStat, Metadata, error)
		GetCountByPhoneNumber(ctx context.Context, phoneNumber string) (int, error)
		DeleteByPhoneAndUser(ctx context.Context, phone string, userID uuid.UUID) error
		GetReportStatistics(ctx context.Context) (ReportStatistics, error)
		GetListReport(ctx context.Context, phone string, pg PaginatedQuery) ([]PhoneReportList, Metadata, error)
	}
	AnnoyanceLevels interface {
		GetIDByCode(ctx context.Context, code string) (uuid.UUID, error)
	}
	PhoneSearches interface {
		Upsert(context.Context, *PhoneSearch) error
	}
	CallVolume interface {
		AddCall(ctx context.Context, callerPhone string, callTime time.Time) error
	}
	PhoneSpamScore interface {
		GetByPhoneNumber(ctx context.Context, phone string) (*PhoneSpamScore, error)
		RecomputeAndUpsert(ctx context.Context, phone string) (*PhoneSpamScore, error)
	}
	SpamModerations interface {
		Create(context.Context, *SpamModeration) error
		Exists(ctx context.Context, phone string) (bool, error)
		GetByPhoneNumber(ctx context.Context, phoneNumber string, pg PaginatedQuery) ([]SpamModeration, Metadata, error)
		GetLatestLabelByPhone(ctx context.Context, phone string) (*SpamModeration, error)
	}
	PhoneNotSpamFeedbacks interface {
		Create(context.Context, *PhoneNotSpamFeedback) error
		GetByPhoneAndUser(ctx context.Context, phone string, userID uuid.UUID) (*PhoneNotSpamFeedback, error)
		GetByPhoneNumber(ctx context.Context, phoneNumber string, pg PaginatedQuery) ([]PhoneNotSpamFeedback, Metadata, error)
	}
}

func NewStorage(db *sql.DB) Storage {
	return Storage{
		Users:                 &UserStore{db},
		PhoneReports:          &PhoneReportStore{db},
		AnnoyanceLevels:       &AnnoyanceLevelStore{db},
		PhoneSearches:         &PhoneSearchStore{db},
		PhoneSpamScore:        &PhoneSpamScoreStore{db},
		SpamModerations:       &SpamModerationStore{db},
		PhoneNotSpamFeedbacks: &PhoneNotSpamFeedbackStore{db},
		CallVolume:            &CallVolumeStore{db},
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
