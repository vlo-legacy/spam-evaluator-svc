package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"
)

type PhoneSpamScore struct {
	Phone     string    `json:"phone"`
	Score     float64   `json:"score"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type PhoneSpamScoreStore struct {
	db *sql.DB
}

func (s *PhoneSpamScoreStore) GetByPhoneNumber(ctx context.Context, phone string) (*PhoneSpamScore, error) {
	query := `
		SELECT
			phone,
			score,
			updated_at
		FROM phone_spam_scores
		WHERE phone = $1
	`

	row := s.db.QueryRowContext(ctx, query, phone)

	var score PhoneSpamScore
	err := row.Scan(
		&score.Phone,
		&score.Score,
		&score.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return &PhoneSpamScore{Phone: phone, Score: 0, UpdatedAt: time.Now()}, nil
		}
		return nil, fmt.Errorf("failed to get spam score for phone %s: %w", phone, err)
	}

	return &score, nil
}

func (s *PhoneSpamScoreStore) RecomputeAndUpsert(ctx context.Context, phone string) (*PhoneSpamScore, error) {
	const (
		weightCall     = 0.02
		weightReport   = 0.10
		weightSearch   = 0.05
		weightFeedback = 0.08

		halfLifeCall     = 3.0 // days
		halfLifeReport   = 30.0
		halfLifeSearch   = 14.0
		halfLifeFeedback = 30.0
	)

	now := time.Now()

	decay := func(t time.Time, halfLife float64) float64 {
		days := now.Sub(t).Hours() / 24
		lambda := math.Ln2 / halfLife
		return math.Exp(-lambda * days)
	}

	type eventSource struct {
		query    string
		weight   float64
		halfLife float64
	}

	sources := []eventSource{
		{
			query:    `SELECT call_time FROM calls WHERE caller_phone = $1`,
			weight:   weightCall,
			halfLife: halfLifeCall,
		},
		{
			query:    `SELECT created_at FROM phone_reports WHERE phone = $1`,
			weight:   weightReport,
			halfLife: halfLifeReport,
		},
		{
			query:    `SELECT searched_at FROM phone_searches WHERE phone = $1`,
			weight:   weightSearch,
			halfLife: halfLifeSearch,
		},
		{
			query:    `SELECT created_at FROM phone_not_spam_feedback WHERE phone = $1`,
			weight:   -weightFeedback, // subtract from score
			halfLife: halfLifeFeedback,
		},
	}

	var score float64

	for _, src := range sources {
		rows, err := s.db.QueryContext(ctx, src.query, phone)
		if err != nil {
			return nil, fmt.Errorf("fetching data from source: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var t time.Time
			if err := rows.Scan(&t); err != nil {
				return nil, fmt.Errorf("scanning timestamp: %w", err)
			}
			score += decay(t, src.halfLife) * src.weight
		}

		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("row iteration: %w", err)
		}
	}

	// Clamp score to [0, 1]
	if score < 0 {
		score = 0
	}
	if score > 1 {
		score = 1
	}

	// Upsert into phone_spam_scores
	query := `
		INSERT INTO phone_spam_scores (phone, score, updated_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (phone) DO UPDATE SET
			score = EXCLUDED.score,
			updated_at = EXCLUDED.updated_at
		RETURNING phone, score, updated_at
	`

	var result PhoneSpamScore
	err := s.db.QueryRowContext(ctx, query, phone, score, now).Scan(
		&result.Phone, &result.Score, &result.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("upsert spam score: %w", err)
	}

	return &result, nil
}
