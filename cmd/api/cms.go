package main

import "net/http"

// GetReportStatistics godoc
// @Summary		Get report statistics (Moderator only)
// @Description	Returns total number of reports and a breakdown by report type. Restricted to moderator use only.
// @Tags			cms
// @Accept			json
// @Produce		json
// @Success		200	{object}	store.ReportStatistics
// @Security		UserIDHeader
// @Router			/v1/cms/phone-reports/statistics [get]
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
