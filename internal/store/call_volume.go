package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type CallVolumeStore struct {
	db *sql.DB
}

func (s *CallVolumeStore) AddCall(ctx context.Context, callerPhone string, callTime time.Time) error {
	query := `
		INSERT INTO call_volume_daily (caller_phone, call_date, call_count)
		VALUES ($1, $2, 1)
		ON CONFLICT (caller_phone, call_date)
		DO UPDATE SET call_count = call_volume_daily.call_count + 1
	`

	callDate := callTime.UTC().Truncate(24 * time.Hour)

	_, err := s.db.ExecContext(ctx, query, callerPhone, callDate)
	if err != nil {
		return fmt.Errorf("failed to add call volume: %w", err)
	}

	return nil
}
