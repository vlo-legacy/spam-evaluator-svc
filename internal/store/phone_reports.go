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
	ErrDuplicateReport = errors.New("a report for this phone number already exists")
)

type PhoneReport struct {
	ID             uuid.UUID `json:"id"`
	PhoneNumberID  uuid.UUID `json:"phone_number_id"`
	AnnoyanceLevel int16     `json:"annoyance_level"`
	SuggestName    string    `json:"suggest_name"`
	ReportType     string    `json:"report_type"`
	Description    string    `json:"description"`
	ReporterUserID uuid.UUID `json:"reporter_user_id"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"-"`
}

type PhoneReportStore struct {
	db *sql.DB
}

func (s *PhoneReportStore) Create(ctx context.Context, report *PhoneReport) error {
	query := `
		INSERT INTO phone_reports (
			id,
			phone_number_id,
			annoyance_level,
			suggest_name,
			report_type,
			description,
			reporter_user_id
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING created_at, updated_at
	`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	report.ID = uuid.New()

	err := s.db.QueryRowContext(
		ctx,
		query,
		report.ID,
		report.PhoneNumberID,
		report.AnnoyanceLevel,
		report.SuggestName,
		report.ReportType,
		report.Description,
		report.ReporterUserID,
	).Scan(
		&report.CreatedAt,
		&report.UpdatedAt,
	)

	if err != nil {
		switch {
		case strings.Contains(err.Error(), `duplicate key value violates unique constraint "phone_reports_unique"`):
			return ErrDuplicateReport
		default:
			return err
		}
	}

	return err
}

func (s *PhoneReportStore) GetByPhoneNumberID(ctx context.Context, phoneNumberID uuid.UUID, pg PaginatedQuery) ([]PhoneReport, Metadata, error) {
	query := `
        SELECT
			count(*) OVER(),
            pr.id,
            pr.phone_number_id,
            pr.annoyance_level,
            pr.suggest_name,
            pr.report_type,
            pr.description,
            pr.reporter_user_id,
            pr.created_at,
            pr.updated_at
        FROM phone_reports pr
        WHERE pr.phone_number_id = $1
        ORDER BY pr.created_at DESC
		LIMIT $2 OFFSET $3
    `

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	rows, err := s.db.QueryContext(ctx, query, phoneNumberID, pg.limit(), pg.offset())
	if err != nil {
		return nil, Metadata{}, err
	}
	defer rows.Close()

	totalRecords := 0
	reports := []PhoneReport{}
	for rows.Next() {
		var r PhoneReport
		if err := rows.Scan(
			&totalRecords,
			&r.ID,
			&r.PhoneNumberID,
			&r.AnnoyanceLevel,
			&r.SuggestName,
			&r.ReportType,
			&r.Description,
			&r.ReporterUserID,
			&r.CreatedAt,
			&r.UpdatedAt,
		); err != nil {
			return nil, Metadata{}, err
		}
		reports = append(reports, r)
	}

	if err := rows.Err(); err != nil {
		return nil, Metadata{}, err
	}
	metadata := calculateMetadata(totalRecords, pg.Page, pg.PageSize)

	return reports, metadata, nil
}

type SuggestNameStat struct {
	SuggestName string `json:"suggest_name"`
	Count       int    `json:"count"`
}

func (s *PhoneReportStore) GetSuggestNameStatistics(ctx context.Context, phoneNumberID uuid.UUID, pg PaginatedQuery) ([]SuggestNameStat, Metadata, error) {
	query := `
		SELECT count(*) OVER(), suggest_name, COUNT(*) 
		FROM phone_reports
		WHERE phone_number_id = $1
		GROUP BY suggest_name
		ORDER BY COUNT(*) DESC
		LIMIT $2 OFFSET $3
	`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	rows, err := s.db.QueryContext(ctx, query, phoneNumberID, pg.limit(), pg.offset())
	if err != nil {
		return nil, Metadata{}, err
	}
	defer rows.Close()

	totalRecords := 0
	stats := []SuggestNameStat{}
	for rows.Next() {
		var stat SuggestNameStat
		if err := rows.Scan(&totalRecords, &stat.SuggestName, &stat.Count); err != nil {
			return nil, Metadata{}, err
		}
		stats = append(stats, stat)
	}

	if err := rows.Err(); err != nil {
		return nil, Metadata{}, err
	}
	metadata := calculateMetadata(totalRecords, pg.Page, pg.PageSize)

	return stats, metadata, nil
}

func (s *PhoneReportStore) GetCountByPhoneNumberID(ctx context.Context, phoneNumberID uuid.UUID) (int, error) {
	query := `
        SELECT COUNT(*)
        FROM phone_reports
        WHERE phone_number_id = $1
    `

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	var count int
	err := s.db.QueryRowContext(ctx, query, phoneNumberID).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}
