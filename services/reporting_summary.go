package services

import (
	"context"
	"time"

	"github.com/muety/wakapi/models"
	v1 "github.com/muety/wakapi/models/compat/wakatime/v1"
	summarytypes "github.com/muety/wakapi/types"
	"github.com/muety/wakapi/utils"
	"gorm.io/gorm"
)

// DailySummaries loads the same per-user summaries for any reporting time zone.
func DailySummaries(ctx context.Context, service ISummaryService, user *models.User, from, to time.Time, filters *models.Filters, now time.Time) ([]*models.Summary, error) {
	intervals := utils.SplitRangeByDays(from, to)
	summaries := make([]*models.Summary, 0, len(intervals))
	for _, interval := range intervals {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		request := summarytypes.NewSummaryRequest(interval.Start, interval.End, user).WithFilters(filters)
		if interval.End.After(now) {
			request.WithoutCache()
		}
		summary, err := service.Generate(request, summarytypes.DefaultProcessingOptions())
		if err != nil {
			return nil, err
		}
		// Present the full reporting day without modifying a cached summary.
		day := *summary
		day.FromTime = models.CustomTime(interval.Start)
		day.ToTime = models.CustomTime(interval.End.Add(-time.Second))
		summaries = append(summaries, &day)
	}
	return summaries, nil
}

func lineChangesQuery(db *gorm.DB, userID string, from, to time.Time) *gorm.DB {
	return db.Model(&models.Heartbeat{}).
		Where("user_id = ? AND time >= ? AND time < ?", userID, from.UTC(), to.UTC())
}

type LineChanges struct {
	AIAdditions    int64 `json:"ai_additions"`
	AIDeletions    int64 `json:"ai_deletions"`
	HumanAdditions int64 `json:"human_additions"`
	HumanDeletions int64 `json:"human_deletions"`
}

func (lines *LineChanges) add(changes LineChanges) {
	lines.AIAdditions += changes.AIAdditions
	lines.AIDeletions += changes.AIDeletions
	lines.HumanAdditions += changes.HumanAdditions
	lines.HumanDeletions += changes.HumanDeletions
}

func DailyLineChanges(db *gorm.DB, userID string, from, to time.Time, project string) (map[string]LineChanges, error) {
	query := lineChangesQuery(db, userID, from, to).
		Select("time, COALESCE(ai_line_changes, 0), COALESCE(human_line_changes, 0)").
		Where("(ai_line_changes <> 0 OR human_line_changes <> 0)")
	if project != "" {
		query = query.Where("project = ?", project)
	}
	rows, err := query.Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	days := make(map[string]LineChanges)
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

func SummaryLineAdditions(db *gorm.DB, userID string, start, end time.Time, filters *models.Filters) (v1.SummariesLineAdditions, error) {
	query := lineChangesQuery(db, userID, start, end).
		Where("(ai_line_changes > 0 OR human_line_changes > 0)")

	for _, filter := range []struct {
		column string
		keys   models.OrFilter
	}{
		{"project", filters.Project},
		{"operating_system", filters.OS},
		{"language", filters.Language},
		{"editor", filters.Editor},
		{"machine", filters.Machine},
		{"branch", filters.Branch},
		{"entity", filters.Entity},
	} {
		if filter.keys.Exists() {
			query = query.Where(filter.column+" IN ?", filter.keys)
		}
	}
	if filters.Label.Exists() {
		projects := db.Model(&models.ProjectLabel{}).Select("project_key").
			Where("user_id = ? AND label IN ?", userID, filters.Label)
		query = query.Where("project IN (?)", projects)
	}

	var additions v1.SummariesLineAdditions
	const totals = `
		COALESCE(SUM(CASE WHEN ai_line_changes > 0 THEN ai_line_changes ELSE 0 END), 0) AS ai_additions,
		COALESCE(SUM(CASE WHEN human_line_changes > 0 THEN human_line_changes ELSE 0 END), 0) AS human_additions
	`
	if filters.Category.Exists() {
		// Group in SQL, then resolve each category using the same rules as durations.
		var groups []struct {
			Category       string
			Type           string
			AIAdditions    int64
			HumanAdditions int64
		}
		if err := query.Select("COALESCE(category, '') AS category, COALESCE(type, '') AS type, " + totals).Group("category, type").Scan(&groups).Error; err != nil {
			return additions, err
		}
		for _, group := range groups {
			heartbeat := models.Heartbeat{Category: group.Category, Type: group.Type}
			category := heartbeat.ActivityCategory()
			if category == "" {
				category = UnknownValue
			}
			if filters.Category.MatchAny(category) {
				additions.AIAdditions += group.AIAdditions
				additions.HumanAdditions += group.HumanAdditions
			}
		}
	} else if err := query.Select(totals).Scan(&additions).Error; err != nil {
		return additions, err
	}
	if total := additions.AIAdditions + additions.HumanAdditions; total > 0 {
		percentage := float64(additions.AIAdditions) * 100 / float64(total)
		additions.AIPercentage = &percentage
	}
	return additions, nil
}
