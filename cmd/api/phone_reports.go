package main

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"gitlab.osdev.cloud/f19/vlo/be/spam-evaluator-svc/internal/store"

	"github.com/google/uuid"
)

type CreatePhoneReportPayload struct {
	AnnoyanceCode string `json:"annoyance_code" validate:"omitempty,oneof=not_desired tired annoying extremely_upset"`
	SuggestName   string `json:"suggest_name" validate:"required,max=50"`
	ReportType    string `json:"report_type" validate:"required,oneof=spam scam advertising"`
	Description   string `json:"description" validate:"max=1000"`
}

// UnifiedReportItem represents a single item that can be either a phone report or not-spam feedback
type UnifiedReportItem struct {
	ID           string    `json:"id"`
	Type         string    `json:"type"` // "phone_report" or "not_spam_feedback"
	Phone        string    `json:"phone"`
	UserID       string    `json:"user_id"`
	CreatedAt    time.Time `json:"created_at"`
	ReporterName *string   `json:"reporter_name,omitempty"`

	// Phone report specific fields
	AnnoyanceLevelID *string `json:"annoyance_level_id,omitempty"`
	SuggestName      *string `json:"suggest_name,omitempty"`
	ReportType       *string `json:"report_type,omitempty"`
	Description      *string `json:"description,omitempty"`

	// Not-spam feedback specific fields
	Reason *string `json:"reason,omitempty"`
}

// MergedReportsResponse represents the unified response for user-specific reports
type MergedReportsResponse struct {
	Count     int                `json:"count"`
	MyReport  *UnifiedReportItem `json:"my_report"`
	MyNotSpam *UnifiedReportItem `json:"my_not_spam"`
}

// CreatePhoneReport godoc
//
//	@Summary		Create a phone report
//	@Description	Submit a phone number report
//	@Tags			phoneReports
//	@Accept			json
//	@Produce		json
//	@Param			phone	path		string						true	"Phone Number"
//	@Param			payload	body		CreatePhoneReportPayload	true	"Phone report payload"
//	@Success		201		{object}	store.PhoneReport
//	@Security		UserIDHeader
//	@Router			/v1/phone-numbers/{phone}/phone-reports [post]
func (app *application) createPhoneReportHandler(w http.ResponseWriter, r *http.Request) {
	phone, err := app.getNormalizedPhoneFromPath(r)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	var payload CreatePhoneReportPayload
	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if err := Validate.Struct(payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	existingFeedback, err := app.store.PhoneNotSpamFeedbacks.GetByPhoneAndUser(r.Context(), phone, getUserIdFromContext(r))
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		app.internalServerError(w, r, err)
		return
	}
	if existingFeedback != nil {
		app.badRequestResponse(w, r, fmt.Errorf("cannot report spam: you have already marked this number as not spam"))
		return
	}

	ctx := r.Context()
	var annoyanceLevelID *uuid.UUID

	if payload.AnnoyanceCode != "" {
		id, err := app.store.AnnoyanceLevels.GetIDByCode(ctx, payload.AnnoyanceCode)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				app.badRequestResponse(w, r, fmt.Errorf("invalid annoyance_code"))
			} else {
				app.internalServerError(w, r, err)
			}
			return
		}
		annoyanceLevelID = &id
	}

	userID := getUserIdFromContext(r)

	report := &store.PhoneReport{
		ID:               uuid.New(),
		Phone:            phone,
		AnnoyanceLevelID: annoyanceLevelID,
		SuggestName:      payload.SuggestName,
		ReportType:       payload.ReportType,
		Description:      payload.Description,
		ReporterUserID:   userID,
	}

	if err := app.store.PhoneReports.Create(ctx, report); err != nil {
		switch {
		case errors.Is(err, store.ErrDuplicateReport):
			app.badRequestResponse(w, r, err)
		default:
			app.internalServerError(w, r, err)
		}
		return
	}

	app.queuePhoneNamedByReport(report)
	app.queueSpamScoreRecompute(phone)

	if err := app.jsonResponse(w, http.StatusCreated, report); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

// GetPhoneReports godoc
//
//	@Summary		Fetch phone reports
//	@Description	Fetches all reports for a given phone number
//	@Tags			phoneReports
//	@Accept			json
//	@Produce		json
//	@Param			phone		path	string	true	"Phone Number"
//	@Param			page		query	int		false	"Page"
//	@Param			pageSize	query	int		false	"PageSize"
//	@Success		200			{array}	store.PhoneReport
//	@Security		UserIDHeader
//	@Router			/v1/phone-numbers/{phone}/phone-reports [get]
func (app *application) getPhoneReportsHandler(w http.ResponseWriter, r *http.Request) {
	phone, err := app.getNormalizedPhoneFromPath(r)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	pg := store.PaginatedQuery{
		PageSize: 20,
		Page:     1,
	}

	pg, err = pg.Parse(r)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if err := Validate.Struct(pg); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	ctx := r.Context()

	reports, metadata, err := app.store.PhoneReports.GetByPhoneNumber(ctx, phone, pg)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := app.jsonResponseWithMetadata(w, http.StatusOK, reports, metadata); err != nil {
		app.internalServerError(w, r, err)
	}
}

// GetMyPhoneReport godoc
//
//	@Summary		Get current user's phone report
//	@Description	Retrieves the phone report submitted by the authenticated user for a given phone number.
//	@Tags			phoneReports
//	@Accept			json
//	@Produce		json
//	@Param			phone	path		string	true	"Phone Number (E.164 format)"
//	@Success		200		{object}	store.PhoneReport
//	@Security		UserIDHeader
//	@Router			/v1/phone-numbers/{phone}/phone-reports/me [get]
func (app *application) getMyPhoneReportHandler(w http.ResponseWriter, r *http.Request) {
	phone, err := app.getNormalizedPhoneFromPath(r)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}
	userID := getUserIdFromContext(r)

	report, err := app.store.PhoneReports.GetByPhoneAndUser(r.Context(), phone, userID)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			app.logger.Warnw("not found", "method", r.Method, "path", r.URL.Path, "error", err.Error())
		default:
			app.internalServerError(w, r, err)
			return
		}
	}

	if err := app.jsonResponse(w, http.StatusOK, report); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

// GetSuggestNameStatistics godoc
//
//	@Summary		Get suggested name statistics
//	@Description	Returns a count of suggested names for a given phone number
//	@Tags			phoneReports
//	@Accept			json
//	@Produce		json
//	@Param			phone		path	string	true	"Phone Number"
//	@Param			page		query	int		false	"Page"
//	@Param			pageSize	query	int		false	"PageSize"
//	@Success		200			{array}	store.SuggestNameStat
//	@Security		UserIDHeader
//	@Router			/v1/phone-numbers/{phone}/suggest-name-statistics [get]
func (app *application) getSuggestNameStatisticsHandler(w http.ResponseWriter, r *http.Request) {
	phone, err := app.getNormalizedPhoneFromPath(r)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	pg := store.PaginatedQuery{
		PageSize: 20,
		Page:     1,
	}

	pg, err = pg.Parse(r)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if err := Validate.Struct(pg); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	ctx := r.Context()

	stats, metadata, err := app.store.PhoneReports.GetSuggestNameStatistics(ctx, phone, pg)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := app.jsonResponseWithMetadata(w, http.StatusOK, stats, metadata); err != nil {
		app.internalServerError(w, r, err)
	}
}

// GetPhoneReportCount godoc
//
//	@Summary		Get report count
//	@Description	Returns the total number of reports for a given phone number
//	@Tags			phoneReports
//	@Accept			json
//	@Produce		json
//	@Param			phone	path		string	true	"Phone Number"
//	@Success		200		{object}	int
//	@Security		UserIDHeader
//	@Router			/v1/phone-numbers/{phone}/phone-reports/count [get]
func (app *application) getPhoneReportsCountHandler(w http.ResponseWriter, r *http.Request) {
	phone, err := app.getNormalizedPhoneFromPath(r)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	ctx := r.Context()

	count, err := app.store.PhoneReports.GetCountByPhoneNumber(ctx, phone)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := app.jsonResponse(w, http.StatusOK, count); err != nil {
		app.internalServerError(w, r, err)
	}
}

// GetReports godoc
//
//	@Summary		Get user's reports
//	@Description	Returns the current user's phone report, not-spam feedback, and total count for a given phone number
//	@Tags			phoneReports
//	@Accept			json
//	@Produce		json
//	@Param			phone	path		string	true	"Phone Number"
//	@Success		200		{object}	MergedReportsResponse
//	@Security		UserIDHeader
//	@Router			/v1/phone-numbers/{phone}/reports [get]
func (app *application) getReportsHandler(w http.ResponseWriter, r *http.Request) {
	phone, err := app.getNormalizedPhoneFromPath(r)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	ctx := r.Context()
	userID := getUserIdFromContext(r)

	// Get current user's phone report
	myReport, err := app.store.PhoneReports.GetByPhoneAndUser(ctx, phone, userID)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		app.internalServerError(w, r, err)
		return
	}

	// Get current user's not-spam feedback
	myNotSpamFeedback, err := app.store.PhoneNotSpamFeedbacks.GetByPhoneAndUser(ctx, phone, userID)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		app.internalServerError(w, r, err)
		return
	}

	// Convert user's phone report to unified item if exists
	var myReportItem *UnifiedReportItem
	if myReport != nil {
		annoyanceLevelIDStr := ""
		if myReport.AnnoyanceLevelID != nil {
			annoyanceLevelIDStr = myReport.AnnoyanceLevelID.String()
		}

		item := UnifiedReportItem{
			ID:               myReport.ID.String(),
			Type:             "phone_report",
			Phone:            myReport.Phone,
			UserID:           myReport.ReporterUserID.String(),
			CreatedAt:        myReport.CreatedAt,
			ReporterName:     myReport.ReporterName,
			AnnoyanceLevelID: &annoyanceLevelIDStr,
			SuggestName:      &myReport.SuggestName,
			ReportType:       &myReport.ReportType,
			Description:      &myReport.Description,
		}
		myReportItem = &item
	}

	// Convert user's not-spam feedback to unified item if exists
	var myNotSpamItem *UnifiedReportItem
	if myNotSpamFeedback != nil {
		item := UnifiedReportItem{
			ID:           myNotSpamFeedback.ID.String(),
			Type:         "not_spam_feedback",
			Phone:        myNotSpamFeedback.Phone,
			UserID:       myNotSpamFeedback.UserID.String(),
			CreatedAt:    myNotSpamFeedback.CreatedAt,
			ReporterName: myNotSpamFeedback.ReporterName,
			Reason:       &myNotSpamFeedback.Reason,
			Description:  &myNotSpamFeedback.Description,
		}
		myNotSpamItem = &item
	}

	// Get total count
	reportsCount, err := app.store.PhoneReports.GetCountByPhoneNumber(ctx, phone)
	if err != nil {
		app.logger.Errorw("error getting phone reports count", "error", err)
		reportsCount = 0
	}

	// feedbackCount, err := app.store.PhoneNotSpamFeedbacks.GetCountByPhoneNumber(ctx, phone)
	// if err != nil {
	// 	app.logger.Errorw("error getting not-spam feedback count", "error", err)
	// 	feedbackCount = 0
	// }

	totalCount := reportsCount // + feedbackCount

	// Create merged response
	mergedResponse := MergedReportsResponse{
		Count:     totalCount,
		MyReport:  myReportItem,
		MyNotSpam: myNotSpamItem,
	}

	if err := app.jsonResponse(w, http.StatusOK, mergedResponse); err != nil {
		app.internalServerError(w, r, err)
	}
}
