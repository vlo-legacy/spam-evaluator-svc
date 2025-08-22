package main

import (
	"net/http"

	"gitlab.osdev.cloud/f19/vlo/be/spam-evaluator-svc/internal/store"
)

type UpdateSpamLabelPayload struct {
	Labels     []string `json:"labels"`
	Note       *string  `json:"note,omitempty" validate:"omitempty,max=1000"`
	BlockLevel string   `json:"block_level"`
}

// GetReportStatistics godoc
//
//	@Summary		Get report statistics (Moderator only)
//	@Description	Returns total number of reports and a breakdown by report type. Restricted to moderator use only.
//	@Tags			cms
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	store.ReportStatistics
//	@Security		UserIDHeader
//	@Router			/v1/cms/phone-reports/statistics [get]
func (app *application) getReportStatisticsHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	stats, err := app.store.PhoneReports.GetReportStatistics(ctx)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := app.jsonResponse(w, http.StatusOK, stats); err != nil {
		app.internalServerError(w, r, err)
	}
}

// GetPhoneReports godoc
//
//	@Summary		Get phone reports
//	@Description	Returns a list of phone reports for a given phone number. Restricted to moderator use only.
//	@Tags			cms
//	@Accept			json
//	@Produce		json
//	@Param			phone		query	string	false	"Phone Number (E.164 format)"
//	@Param			page		query	int		false	"Page"
//	@Param			pageSize	query	int		false	"PageSize"
//	@Success		200			{array}	store.PhoneReportList
//	@Security		UserIDHeader
//	@Router			/v1/cms/phone-reports [get]
func (app *application) getPhoneReports(w http.ResponseWriter, r *http.Request) {
	phone, err := app.getNormalizedPhoneFromQuery(r)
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
	reports, metadata, err := app.store.PhoneReports.GetListReport(ctx, phone, pg)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := app.jsonResponseWithMetadata(w, http.StatusOK, reports, metadata); err != nil {
		app.internalServerError(w, r, err)
	}
}
