package api

import (
	"net/http"
	"strings"
	"time"

	conf "github.com/muety/wakapi/config"
	"github.com/muety/wakapi/helpers"
	"github.com/muety/wakapi/internal/utilities"
	"github.com/muety/wakapi/models"
	"github.com/muety/wakapi/services"
	"github.com/muety/wakapi/utils"
)

func (a *APIv1) GetDurations(w http.ResponseWriter, r *http.Request) {
	a.getDurations(w, r, false)
}

func (a *APIv1) GetCompatDurations(w http.ResponseWriter, r *http.Request) {
	a.getDurations(w, r, true)
}

func (a *APIv1) getDurations(w http.ResponseWriter, r *http.Request, compat bool) {
	user, err := utilities.CheckEffectiveUser(w, r, a.services.Users(), "current")
	if err != nil {
		helpers.RespondJSON(w, r, http.StatusUnauthorized, map[string]interface{}{
			"message": http.StatusText(http.StatusUnauthorized),
		})
		return
	}

	a.durationsForUser(w, r, user, compat, "")
}

func (a *APIv1) durationsForUser(w http.ResponseWriter, r *http.Request, user *models.User, compat bool, reportingTimezone string) {
	params := r.URL.Query()
	sliceBy := strings.ToLower(params.Get("slice_by"))
	timezone := user.TZ()
	if reportingTimezone == "" {
		reportingTimezone = params.Get("timezone")
	}
	if name := reportingTimezone; name != "" {
		var err error
		timezone, err = time.LoadLocation(name)
		if err != nil {
			helpers.RespondJSON(w, r, http.StatusBadRequest, map[string]string{"error": "invalid timezone"})
			return
		}
	} else if sliceBy == services.SliceByFocus && timezone == time.Local {
		// The focus dashboard needs a timezone name supported by Intl.
		timezone = time.UTC
	}
	date, err := time.Parse(time.DateOnly, params.Get("date"))
	if err != nil {
		helpers.RespondJSON(w, r, http.StatusBadRequest, map[string]string{"error": "invalid date"})
		return
	}
	from := utils.ReportingMidnight(date, timezone)
	to := utils.ReportingMidnight(date.AddDate(0, 0, 1), timezone)
	if sliceBy == "" {
		sliceBy = services.SliceByEntity
		if compat {
			sliceBy = services.SliceByProject
		}
	}
	if !services.AllowedSliceBy[sliceBy] {
		helpers.RespondJSON(w, r, http.StatusBadRequest, map[string]string{"error": "unsupported slice_by value"})
		return
	}
	options, err := helpers.ParseDurationOptions(params)
	if err != nil {
		helpers.RespondJSON(w, r, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	filters := &models.Filters{}
	if project := params.Get("project"); project != "" {
		filters.With(models.SummaryProject, project)
	}
	for _, branch := range strings.Split(params.Get("branches"), ",") {
		if branch = strings.TrimSpace(branch); branch != "" {
			filters.With(models.SummaryBranch, branch)
		}
	}
	intervals, err := a.services.Duration().Get(from, to, user, filters, options)
	if err != nil {
		conf.Log().Request(r).Error("Error computing attributed durations", "error", err)
		helpers.RespondJSON(w, r, http.StatusInternalServerError, map[string]string{"error": "error computing durations"})
		return
	}
	blocks := services.ProjectDurations(intervals, sliceBy)
	if compat {
		helpers.RespondJSON(w, r, http.StatusOK, map[string]any{
			"data": blocks, "start": from.UTC(), "end": to.UTC(), "timezone": timezone.String(),
		})
		return
	}
	helpers.RespondJSON(w, r, http.StatusOK, models.DurationResult{
		Data: blocks, Start: from.UTC(), End: to.UTC(), Timezone: timezone.String(), GrandTotal: intervals.GrandTotal(),
		ReportingToday: time.Now().In(timezone).Format(time.DateOnly),
	})
}
