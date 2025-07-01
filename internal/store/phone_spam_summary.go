package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type PhoneSpamSummary struct {
	Phone           string     `json:"phone"`
	ReporterCount   int        `json:"reporterCount"`
	SearcherCount   int        `json:"searcherCount"`
	FirstReportTime *time.Time `json:"firstReportTime,omitempty"`
	LastReportTime  *time.Time `json:"lastReportTime,omitempty"`
	FirstSearchTime *time.Time `json:"firstSearchTime,omitempty"`
	LastSearchTime  *time.Time `json:"lastSearchTime,omitempty"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}

type PhoneSpamSummaryStore struct {
	db *sql.DB
}

func (s *PhoneSpamSummaryStore) GetByPhoneNumber(ctx context.Context, phone string) (*PhoneSpamSummary, error) {
	query := `
		SELECT
			phone,
			reporter_count,
			searcher_count,
			first_report_time,
			last_report_time,
			first_search_time,
			last_search_time,
			updated_at
		FROM phone_spam_summary
		WHERE phone = $1
	`

	row := s.db.QueryRowContext(ctx, query, phone)

	var stats PhoneSpamSummary
	err := row.Scan(
		&stats.Phone,
		&stats.ReporterCount,
		&stats.SearcherCount,
		&stats.FirstReportTime,
		&stats.LastReportTime,
		&stats.FirstSearchTime,
		&stats.LastSearchTime,
		&stats.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get spam statistics for phone %s: %w", phone, err)
	}

	return &stats, nil
}

func (s *PhoneSpamSummaryStore) RecomputeAndUpsert(ctx context.Context, phone string) (*PhoneSpamSummary, error) {
	query := `
	WITH new_stats AS (
	  SELECT
	    $1 AS phone,
	    (SELECT COUNT(*) FROM phone_reports WHERE phone = $1) AS reporter_count,
	    (SELECT COUNT(DISTINCT searcher_user_id) FROM phone_searches WHERE phone = $1 AND search_type = 'manual') AS searcher_count,
	    (SELECT MIN(created_at) FROM phone_reports WHERE phone = $1) AS first_report_time,
	    (SELECT MAX(created_at) FROM phone_reports WHERE phone = $1) AS last_report_time,
	    (SELECT MIN(searched_at) FROM phone_searches WHERE phone = $1 AND search_type = 'manual') AS first_search_time,
	    (SELECT MAX(searched_at) FROM phone_searches WHERE phone = $1 AND search_type = 'manual') AS last_search_time,
	    NOW() AS updated_at
	)
	INSERT INTO phone_spam_summary (
	  phone, reporter_count, searcher_count,
	  first_report_time, last_report_time,
	  first_search_time, last_search_time, updated_at
	)
	SELECT * FROM new_stats
	ON CONFLICT (phone) DO UPDATE SET
	  reporter_count = EXCLUDED.reporter_count,
	  searcher_count = EXCLUDED.searcher_count,
	  first_report_time = EXCLUDED.first_report_time,
	  last_report_time = EXCLUDED.last_report_time,
	  first_search_time = EXCLUDED.first_search_time,
	  last_search_time = EXCLUDED.last_search_time,
	  updated_at = NOW()
	RETURNING phone, reporter_count, searcher_count,
	          first_report_time, last_report_time,
	          first_search_time, last_search_time, updated_at;
	`

	var stats PhoneSpamSummary
	err := s.db.QueryRowContext(ctx, query, phone).Scan(
		&stats.Phone,
		&stats.ReporterCount,
		&stats.SearcherCount,
		&stats.FirstReportTime,
		&stats.LastReportTime,
		&stats.FirstSearchTime,
		&stats.LastSearchTime,
		&stats.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("recompute and return stats: %w", err)
	}

	return &stats, nil
}
