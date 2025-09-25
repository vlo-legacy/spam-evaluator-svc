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
		CreateOrUpdate(ctx context.Context, user *User) error
		Delete(ctx context.Context, userID uuid.UUID) error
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
		GetPhoneNumbersInDateRange(ctx context.Context, fromDate, toDate time.Time) ([]string, error)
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
		GetCountByPhoneNumber(ctx context.Context, phone string) (int, error)
	}
	CategorizerProbability interface {
		GetByWord(ctx context.Context, word string) (*CategorizerProbability, error)
		GetByID(ctx context.Context, id uuid.UUID) (*CategorizerProbability, error)
		Create(ctx context.Context, cp *CategorizerProbability) error
		Update(ctx context.Context, cp *CategorizerProbability) error
		Delete(ctx context.Context, id uuid.UUID) error
		GetList(ctx context.Context, pg PaginatedQuery) ([]CategorizerProbability, Metadata, error)
	}
}

func NewStorage(db *sql.DB) Storage {
	return Storage{
		Users:                  &UserStore{db},
		PhoneReports:           &PhoneReportStore{db},
		AnnoyanceLevels:        &AnnoyanceLevelStore{db},
		PhoneSearches:          &PhoneSearchStore{db},
		PhoneSpamScore:         &PhoneSpamScoreStore{db},
		SpamModerations:        &SpamModerationStore{db},
		PhoneNotSpamFeedbacks:  &PhoneNotSpamFeedbackStore{db},
		CallVolume:             &CallVolumeStore{db},
		CategorizerProbability: &CategorizerProbabilityStore{db},
	}
}

// SystemStats represents system-wide statistics
type SystemStats struct {
	TotalPhoneReports  int       `json:"totalPhoneReports"`
	TotalPhoneSearches int       `json:"totalPhoneSearches"`
	TotalCallVolume    int       `json:"totalCallVolume"`
	TotalSpamScores    int       `json:"totalSpamScores"`
	LastUpdated        time.Time `json:"lastUpdated"`
}

// GetUniquePhoneNumbers returns unique phone numbers from all relevant tables
func (s Storage) GetUniquePhoneNumbers(ctx context.Context, limit int) ([]string, error) {
	query := `
		WITH unique_phones AS (
			SELECT DISTINCT phone FROM phone_reports
			UNION
			SELECT DISTINCT phone FROM phone_searches
			UNION
			SELECT DISTINCT caller_phone AS phone FROM call_volume_daily
			UNION
			SELECT DISTINCT phone FROM phone_not_spam_feedback
			UNION
			SELECT DISTINCT phone FROM phone_spam_scores
		)
		SELECT phone FROM unique_phones
		ORDER BY phone
		LIMIT $1
	`

	rows, err := s.PhoneReports.(*PhoneReportStore).db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var phoneNumbers []string
	for rows.Next() {
		var phone string
		if err := rows.Scan(&phone); err != nil {
			return nil, err
		}
		phoneNumbers = append(phoneNumbers, phone)
	}

	return phoneNumbers, rows.Err()
}

// GetSystemStats returns system-wide statistics
func (s Storage) GetSystemStats(ctx context.Context) (*SystemStats, error) {
	stats := &SystemStats{
		LastUpdated: time.Now(),
	}

	db := s.PhoneReports.(*PhoneReportStore).db

	// Get total phone reports
	err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM phone_reports").Scan(&stats.TotalPhoneReports)
	if err != nil {
		return nil, err
	}

	// Get total phone searches
	err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM phone_searches").Scan(&stats.TotalPhoneSearches)
	if err != nil {
		return nil, err
	}

	// Get total call volume entries
	err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM call_volume_daily").Scan(&stats.TotalCallVolume)
	if err != nil {
		return nil, err
	}

	// Get total spam scores
	err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM phone_spam_scores").Scan(&stats.TotalSpamScores)
	if err != nil {
		return nil, err
	}

	return stats, nil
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
