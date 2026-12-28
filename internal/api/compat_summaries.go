package api

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/duke-git/lancet/v2/datetime"
	"github.com/muety/wakapi/helpers"
	"github.com/muety/wakapi/internal/utilities"
	"github.com/muety/wakapi/models"
	v1 "github.com/muety/wakapi/models/compat/wakatime/v1"
	"github.com/muety/wakapi/services"
	"github.com/muety/wakapi/utils"
)

// TODO: Support parameters: project, branches, timeout, writes_only
// See https://wakatime.com/developers#summaries.
// Timezone can be specified via an offset suffix (e.g. +02:00) in date strings.
// Requires https://github.com/muety/wakapi/issues/108.

// @Summary Retrieve WakaTime-compatible summaries
// @Description Mimics https://wakatime.com/developers#summaries.
// @ID get-wakatime-summaries
// @Tags wakatime
// @Produce json
// @Param user path string true "User ID to fetch data for (or 'current')"
// @Param range query string false "Range interval identifier" Enums(today, yesterday, week, month, year, 7_days, last_7_days, 30_days, last_30_days, 6_months, last_6_months, 12_months, last_12_months, last_year, any, all_time)
// @Param start query string false "Start date (e.g. '2021-02-07')"
// @Param end query string false "End date (e.g. '2021-02-08')"
// @Param project query string false "Project to filter by"
// @Param language query string false "Language to filter by"
// @Param editor query string false "Editor to filter by"
// @Param operating_system query string false "OS to filter by"
// @Param machine query string false "Machine to filter by"
// @Param label query string false "Project label to filter by"
// @Security ApiKeyAuth
// @Success 200 {object} v1.SummariesViewModel
// @Router /compat/wakatime/v1/users/{user}/summaries [get]
func (a *APIv1) GetSummaries(w http.ResponseWriter, r *http.Request) {
	user, err := utilities.CheckEffectiveUser(w, r, a.services.Users(), "current")
	if err != nil {
		return // response was already sent by util function
	}

	start, end, err, status := a.ComputeTimeRange(r, user)
	if err != nil {
		w.WriteHeader(status)
		w.Write([]byte(err.Error()))
		return
	}

	vm, err := a.dashboardSummaries(r, user, start, end.Add(time.Nanosecond))
	if err != nil {
		slog.ErrorContext(r.Context(), "could not load dashboard summaries", "error", err)
		a.respondWithError(w, r, http.StatusInternalServerError, "Could not load summaries")
		return
	}

	if r.URL.Query().Get("include_latest_machine") == "true" {
		if latest, err := a.services.Heartbeat().GetLatestByUser(user); err == nil && latest != nil {
			vm.LatestMachine = &v1.SummariesLatestMachine{
				Name:            latest.Machine,
				OperatingSystem: latest.OperatingSystem,
			}
		}
	}

	helpers.RespondJSON(w, r, http.StatusOK, vm)
}

func (a *APIv1) dashboardSummaries(r *http.Request, user *models.User, from, to time.Time) (*v1.SummariesViewModel, error) {
	filters := helpers.ParseSummaryFilters(r)
	service := a.services.Summary()
	now := time.Now()
	summaries, err := services.DailySummaries(r.Context(), service, user, from, to, filters, now)
	if err != nil {
		return nil, err
	}
	writePercentage, err := service.GetHeartbeatsWritePercentage(user.ID, from, to.Add(-time.Nanosecond), r.URL.Query().Get("project"))
	if err != nil {
		return nil, err
	}
	lineAdditions, err := services.SummaryLineAdditions(a.db.WithContext(r.Context()), user.ID, from, to, filters)
	if err != nil {
		return nil, err
	}
	vm := v1.NewSummariesFrom(summaries)
	vm.ReportingStart = from.Format(time.DateOnly)
	vm.ReportingEnd = to.Add(-time.Nanosecond).In(from.Location()).Format(time.DateOnly)
	vm.ReportingToday = now.In(from.Location()).Format(time.DateOnly)
	vm.LineAdditions = lineAdditions
	vm.WritePercentage = writePercentage
	return vm, nil
}

// ComputeTimeRange extracts and computes the start and end time from request parameters
// Returns the computed start and end times, along with any error and HTTP status code
func (a *APIv1) ComputeTimeRange(r *http.Request, user *models.User) (time.Time, time.Time, error, int) {
	params := r.URL.Query()
	rangeParam, startParam, endParam, tzParam := params.Get("range"), params.Get("start"), params.Get("end"), params.Get("timezone")

	timezone := user.TZ()
	if tzParam != "" {
		if tz, err := time.LoadLocation(tzParam); err == nil {
			timezone = tz
		}
	}

	if params.Get("dashboard") == "true" && rangeParam == "" {
		if endParam == "" {
			endParam = time.Now().In(timezone).Format(time.DateOnly)
		}
		last, err := time.Parse(time.DateOnly, endParam)
		if err != nil {
			return time.Time{}, time.Time{}, errors.New("invalid 'end' date"), http.StatusBadRequest
		}
		if startParam == "" {
			startParam = last.AddDate(0, 0, -6).Format(time.DateOnly)
		}
		first, err := time.Parse(time.DateOnly, startParam)
		if err != nil || first.After(last) {
			return time.Time{}, time.Time{}, errors.New("invalid 'start' date"), http.StatusBadRequest
		}
		return utils.ReportingMidnight(first, timezone),
			utils.ReportingMidnight(last.AddDate(0, 0, 1), timezone).Add(-time.Nanosecond), nil, http.StatusOK
	}

	var start, end time.Time
	if rangeParam != "" {
		// range param takes precedence
		if err, parsedFrom, parsedTo := helpers.ResolveIntervalRawTZ(rangeParam, timezone); err == nil {
			start, end = parsedFrom, parsedTo
		} else {
			return time.Time{}, time.Time{}, errors.New("invalid 'range' parameter"), http.StatusBadRequest
		}
	} else if err, parsedFrom, parsedTo := helpers.ResolveIntervalRawTZ(startParam, timezone); err == nil && startParam == endParam {
		// also accept start param to be a range param
		start, end = parsedFrom, parsedTo
	} else {
		// eventually, consider start and end params a date
		var err error

		start, err = helpers.ParseDateTimeTZ(strings.Replace(startParam, " ", "+", 1), timezone)
		if err != nil {
			return time.Time{}, time.Time{}, errors.New("missing required 'start' parameter"), http.StatusBadRequest
		}

		end, err = helpers.ParseDateTimeTZ(strings.Replace(endParam, " ", "+", 1), timezone)
		if err != nil {
			return time.Time{}, time.Time{}, errors.New("missing required 'end' parameter"), http.StatusBadRequest
		}
	}

	// wakatime interprets end date as "inclusive", wakapi usually as "exclusive"
	// i.e. for wakatime, an interval 2021-04-29 - 2021-04-29 is actually 2021-04-29 - 2021-04-30,
	// while for wakapi it would be empty
	// see https://github.com/muety/wakapi/issues/192
	end = datetime.EndOfDay(end)

	if !end.After(start) {
		return time.Time{}, time.Time{}, errors.New("'end' date must be after 'start' date"), http.StatusBadRequest
	}

	return start, end, nil, http.StatusOK
}
