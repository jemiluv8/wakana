package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/muety/wakapi/helpers"
	"github.com/muety/wakapi/models"
	summarytypes "github.com/muety/wakapi/types"
	"github.com/muety/wakapi/utils"
	"gorm.io/gorm"
)

const (
	maxPublicProfileDays     = 365
	publicProfileActivityTTL = 24 * time.Hour
)

type publicActivityDay struct {
	Date    string  `json:"date"`
	Seconds float64 `json:"seconds"`
}

type publicActivityItem struct {
	Name    string  `json:"name"`
	Seconds float64 `json:"seconds"`
}

type publicProfileActivity struct {
	Days               []publicActivityDay             `json:"days"`
	Breakdowns         map[string][]publicActivityItem `json:"breakdowns"`
	AICodingPercentage *float64                        `json:"ai_coding_percentage"`
}

func (a *APIv1) GetPublicProfile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var user models.User
	err := a.db.WithContext(r.Context()).First(&user, "id = ?", chi.URLParam(r, "user")).Error
	if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && user.ShareDataMaxDays == 0) {
		a.respondWithError(w, r, http.StatusNotFound, "Public profile not found")
		return
	}
	if err != nil {
		a.respondWithError(w, r, http.StatusInternalServerError, "Could not load public profile")
		return
	}

	days := user.ShareDataMaxDays
	if days < 0 || days > maxPublicProfileDays {
		days = maxPublicProfileDays
	}
	activity, err := a.getPublicProfileActivity(r.Context(), &user, days)
	if err != nil {
		a.respondWithError(w, r, http.StatusInternalServerError, "Could not load public activity")
		return
	}

	breakdowns := make(map[string][]publicActivityItem)
	for key, shared := range map[string]bool{
		"categories":        true,
		"languages":         user.ShareLanguages,
		"editors":           user.ShareEditors,
		"operating_systems": user.ShareOSs,
		"projects":          user.ShareProjects,
	} {
		if shared && len(activity.Breakdowns[key]) > 0 {
			breakdowns[key] = activity.Breakdowns[key]
		}
	}
	activity.Breakdowns = breakdowns

	response := map[string]any{
		"name":             user.Name,
		"username":         user.Username,
		"bio":              user.Bio,
		"github_handle":    user.GithubHandle,
		"twitter_handle":   user.TwitterHandle,
		"linked_in_handle": user.LinkedInHandle,
		"hireable":         user.Hireable,
		"activity":         activity,
	}
	if user.ShowEmailInPublic {
		response["email"] = user.Email
	}
	helpers.RespondJSON(w, r, http.StatusOK, response)
}

func (a *APIv1) getPublicProfileActivity(ctx context.Context, user *models.User, days int) (publicProfileActivity, error) {
	timezone := user.TZ()
	cacheKey := fmt.Sprintf("public-profile-activity:%s:%d:%s", user.ID, days, timezone)
	if cached, ok := a.cache.Get(cacheKey); ok {
		return cached.(publicProfileActivity), nil
	}

	to := a.Now().In(timezone)
	activity, err := a.generateActivity(ctx, user, activityStart(to, days), to, nil)
	if err == nil {
		a.cache.Set(cacheKey, activity, publicProfileActivityTTL)
	}
	return activity, err
}

func activityStart(to time.Time, days int) time.Time {
	today := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, to.Location())
	return today.AddDate(0, 0, 1-days)
}

func (a *APIv1) generateActivity(ctx context.Context, user *models.User, from, to time.Time, dailyCategories map[string]map[string]float64) (publicProfileActivity, error) {
	activity := publicProfileActivity{
		Days:       make([]publicActivityDay, 0),
		Breakdowns: make(map[string][]publicActivityItem),
	}
	totals := map[string]map[string]float64{
		"categories":        {},
		"languages":         {},
		"editors":           {},
		"operating_systems": {},
		"projects":          {},
	}
	options := summarytypes.DefaultProcessingOptions().WithoutProjectLabels().WithoutCache()
	summaryService := a.services.Summary()
	for _, interval := range utils.SplitRangeByDays(from, to) {
		if err := ctx.Err(); err != nil {
			return activity, err
		}
		request := summarytypes.NewSummaryRequest(interval.Start, interval.End, user)
		summary, err := summaryService.Generate(request, options)
		if err != nil {
			return activity, err
		}
		date := interval.Start.Format(time.DateOnly)
		activity.Days = append(activity.Days, publicActivityDay{Date: date, Seconds: summary.TotalTime().Seconds()})
		if dailyCategories != nil {
			dailyCategories[date] = make(map[string]float64, len(summary.Categories))
		}
		for _, item := range summary.Categories {
			category := strings.ReplaceAll(strings.ToLower(item.Key), "_", " ")
			totals["categories"][category] += float64(item.Total)
			if dailyCategories != nil {
				dailyCategories[date][category] += float64(item.Total)
			}
		}
		for key, items := range map[string]models.SummaryItems{
			"languages":         summary.Languages,
			"editors":           summary.Editors,
			"operating_systems": summary.OperatingSystems,
			"projects":          summary.Projects,
		} {
			for _, item := range items {
				totals[key][item.Key] += float64(item.Total)
			}
		}
	}
	if today := to.Format(time.DateOnly); len(activity.Days) == 0 || activity.Days[len(activity.Days)-1].Date != today {
		activity.Days = append(activity.Days, publicActivityDay{Date: today})
	}
	for key, group := range totals {
		items := make([]publicActivityItem, 0, len(group))
		for name, seconds := range group {
			if seconds > 0 {
				items = append(items, publicActivityItem{Name: name, Seconds: seconds})
			}
		}
		sort.Slice(items, func(i, j int) bool {
			if items[i].Seconds == items[j].Seconds {
				return items[i].Name < items[j].Name
			}
			return items[i].Seconds > items[j].Seconds
		})
		if key != "categories" && len(items) > 10 {
			items = items[:10]
		}
		activity.Breakdowns[key] = items
	}
	categories := totals["categories"]
	aiSeconds := categories["ai coding"]
	if codingSeconds := categories["coding"] + aiSeconds; codingSeconds > 0 {
		percentage := 100 * aiSeconds / codingSeconds
		activity.AICodingPercentage = &percentage
	}

	return activity, nil
}
