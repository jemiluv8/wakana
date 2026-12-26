package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/helpers"
	"github.com/muety/wakapi/middlewares"
	"github.com/muety/wakapi/models"
	"github.com/muety/wakapi/repositories"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const insightsDays = 365

type lineChanges struct {
	AIAdditions    int64 `json:"ai_additions"`
	AIDeletions    int64 `json:"ai_deletions"`
	HumanAdditions int64 `json:"human_additions"`
	HumanDeletions int64 `json:"human_deletions"`
}

type insightsActivity struct {
	publicProfileActivity
	DailyCategories  map[string]map[string]float64 `json:"daily_categories"`
	DailyLineChanges map[string]lineChanges        `json:"daily_line_changes"`
}

type insightsSnapshot struct {
	Timezone  string           `json:"timezone"`
	ExpiresAt time.Time        `json:"expires_at"`
	Activity  insightsActivity `json:"activity"`
}

func (a *APIv1) GetInsights(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	user := middlewares.GetPrincipal(r)
	if user == nil {
		a.respondWithError(w, r, http.StatusUnauthorized, "Unauthorized")
		return
	}

	activity, err := a.getOrRefreshInsights(r.Context(), user)
	if err != nil {
		slog.ErrorContext(r.Context(), "could not load Insights", "error", err)
		a.respondWithError(w, r, http.StatusInternalServerError, "Could not load Insights")
		return
	}
	helpers.RespondJSON(w, r, http.StatusOK, activity)
}

func (a *APIv1) GetDailyLineChanges(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	user := middlewares.GetPrincipal(r)
	if user == nil {
		a.respondWithError(w, r, http.StatusUnauthorized, "Unauthorized")
		return
	}

	start, end, err, status := a.ComputeTimeRange(r, user)
	if err != nil {
		a.respondWithError(w, r, status, err.Error())
		return
	}

	// The dashboard includes the selected end date.
	project := r.URL.Query().Get("project")
	days, err := a.dailyLineChanges(r.Context(), user.ID, start, end.Add(time.Nanosecond), project)
	if err != nil {
		slog.ErrorContext(r.Context(), "could not load daily line changes", "error", err)
		a.respondWithError(w, r, http.StatusInternalServerError, "Could not load daily line changes")
		return
	}
	helpers.RespondJSON(w, r, http.StatusOK, days)
}

func nextInsightsRefresh(now time.Time) time.Time {
	now = now.UTC()
	return time.Date(now.Year(), now.Month(), now.Day()+7-int(now.Weekday()), 0, 0, 0, 0, time.UTC)
}

func (a *APIv1) getOrRefreshInsights(ctx context.Context, user *models.User) (insightsActivity, error) {
	timezone := user.TZ()
	to := a.Now().In(timezone)
	key := config.KeyInsightsPrefix + user.ID
	stored, err := a.services.KeyValue().GetString(key)
	if err == nil {
		var snapshot insightsSnapshot
		if err := json.Unmarshal([]byte(stored.Value), &snapshot); err != nil {
			slog.WarnContext(ctx, "invalid cached Insights snapshot", "error", err)
		} else if snapshot.Timezone == timezone.String() && to.Before(snapshot.ExpiresAt) {
			return snapshot.Activity, nil
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return insightsActivity{}, fmt.Errorf("read Insights snapshot: %w", err)
	}

	from := activityStart(to, insightsDays)
	categories := make(map[string]map[string]float64, insightsDays)
	activity, err := a.generateActivity(ctx, user, from, to, categories)
	if err != nil {
		return insightsActivity{}, fmt.Errorf("generate activity: %w", err)
	}
	lines, err := a.dailyLineChanges(ctx, user.ID, from, to, "")
	if err != nil {
		return insightsActivity{}, fmt.Errorf("load line changes: %w", err)
	}

	response := insightsActivity{publicProfileActivity: activity, DailyCategories: categories, DailyLineChanges: lines}
	snapshot := insightsSnapshot{Timezone: timezone.String(), ExpiresAt: nextInsightsRefresh(to), Activity: response}
	if err := a.saveInsightsSnapshot(ctx, user.ID, key, snapshot); err != nil {
		return insightsActivity{}, fmt.Errorf("save Insights snapshot: %w", err)
	}
	return response, nil
}

func (a *APIv1) saveInsightsSnapshot(ctx context.Context, userID, key string, snapshot insightsSnapshot) error {
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	return a.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Serialize cache writes with deletion of the owning account.
		var user models.User
		if err := tx.Select("id").Clauses(clause.Locking{Strength: "KEY SHARE"}).First(&user, "id = ?", userID).Error; err != nil {
			return err
		}
		return repositories.NewKeyValueRepository(tx).PutString(&models.KeyStringValue{Key: key, Value: string(encoded)})
	})
}

func (a *APIv1) dailyLineChanges(ctx context.Context, userID string, from, to time.Time, project string) (map[string]lineChanges, error) {
	query := a.db.WithContext(ctx).Model(&models.Heartbeat{}).
		Select("time, COALESCE(ai_line_changes, 0), COALESCE(human_line_changes, 0)").
		Where("user_id = ? AND time >= ? AND time < ?", userID, from.UTC(), to.UTC()).
		Where("(ai_line_changes <> 0 OR human_line_changes <> 0)")
	if project != "" {
		query = query.Where("project = ?", project)
	}
	rows, err := query.Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	days := make(map[string]lineChanges)
	for rows.Next() {
		var stamp time.Time
		var ai, human int64
		if err := rows.Scan(&stamp, &ai, &human); err != nil {
			return nil, err
		}
		date := stamp.In(from.Location()).Format(time.DateOnly)
		day := days[date]
		day.AIAdditions += max(ai, 0)
		day.AIDeletions += max(-ai, 0)
		day.HumanAdditions += max(human, 0)
		day.HumanDeletions += max(-human, 0)
		days[date] = day
	}
	return days, rows.Err()
}
