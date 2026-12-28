package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/muety/wakapi/models"
	"golang.org/x/sync/errgroup"
)

type OrganizationContributor struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	LineChanges LineChanges `json:"line_changes"`
}

type OrganizationActivity struct {
	Date       string             `json:"date"`
	MemberID   string             `json:"member_id"`
	Projects   map[string]float64 `json:"projects"`
	Categories map[string]float64 `json:"categories"`
	Seconds    float64            `json:"seconds"`
}

var (
	ErrOrganizationSummaryDates = errors.New("start and end must be ordered YYYY-MM-DD dates")
	ErrOrganizationSummaryRange = errors.New("select up to 366 days")
)

type OrganizationSummary struct {
	Start            string                    `json:"start"`
	End              string                    `json:"end"`
	Organization     OrganizationView          `json:"organization"`
	Contributors     []OrganizationContributor `json:"contributors"`
	Activity         []OrganizationActivity    `json:"activity"`
	ActiveSeconds    float64                   `json:"active_seconds"`
	AIAdditions      int64                     `json:"ai_additions"`
	DailyLineChanges map[string]LineChanges    `json:"daily_line_changes"`
	HumanAdditions   int64                     `json:"human_additions"`
}

func (s *OrganizationService) Summary(slug, start, end string, now time.Time, summaryService ISummaryService) (OrganizationSummary, error) {
	result := OrganizationSummary{
		Contributors:     []OrganizationContributor{},
		Activity:         []OrganizationActivity{},
		DailyLineChanges: make(map[string]LineChanges),
	}
	org, err := s.Get(slug)
	if err != nil {
		return result, err
	}
	result.Organization = org
	from, to, err := org.ReportingRange(start, end, now)
	if err != nil {
		return result, err
	}
	result.Start = from.Format(time.DateOnly)
	result.End = to.Add(-time.Nanosecond).Format(time.DateOnly)

	var members []models.User
	err = s.db.Model(&models.User{}).
		Select("users.id, users.name, users.email, users.heartbeats_timeout_sec, users.exclude_unknown_projects").
		Joins("JOIN organization_members AS m ON m.user_id = users.id").
		Where("m.organization_id = ?", org.ID).
		Where("EXISTS (SELECT 1 FROM organization_members AS viewer WHERE viewer.organization_id = m.organization_id AND viewer.user_id = ?)", s.userID).
		Order("users.id").Scan(&members).Error
	if err != nil {
		return result, err
	}

	memberSummaries := make([]organizationMemberSummary, len(members))
	group, ctx := errgroup.WithContext(s.db.Statement.Context)
	// Each member can require one database-backed summary per reporting day.
	group.SetLimit(4)
	for index := range members {
		if ctx.Err() != nil {
			break
		}
		group.Go(func() error {
			memberSummary, err := s.summarizeMember(ctx, &members[index], from, to, now, summaryService)
			memberSummaries[index] = memberSummary
			return err
		})
	}
	if err := group.Wait(); err != nil {
		return result, err
	}
	if err := s.db.Statement.Context.Err(); err != nil {
		return result, err
	}

	// Merge in member order after all workers have finished.
	for _, member := range memberSummaries {
		result.Contributors = append(result.Contributors, member.contributor)
		result.Activity = append(result.Activity, member.activity...)
		result.ActiveSeconds += member.activeSeconds
		result.AIAdditions += member.contributor.LineChanges.AIAdditions
		result.HumanAdditions += member.contributor.LineChanges.HumanAdditions
		for date, changes := range member.dailyLineChanges {
			day := result.DailyLineChanges[date]
			day.add(changes)
			result.DailyLineChanges[date] = day
		}
	}
	return result, nil
}

type organizationMemberSummary struct {
	contributor      OrganizationContributor
	activity         []OrganizationActivity
	activeSeconds    float64
	dailyLineChanges map[string]LineChanges
}

func OrganizationMemberName(member *models.User, isViewer bool) string {
	if name := strings.TrimSpace(member.Name); name != "" {
		return name
	}
	if isViewer {
		return "You"
	}
	if email := strings.TrimSpace(member.Email); email != "" {
		return email
	}
	return "Member"
}

func (s *OrganizationService) summarizeMember(ctx context.Context, member *models.User, from, to, now time.Time, summaryService ISummaryService) (organizationMemberSummary, error) {
	result := organizationMemberSummary{
		contributor: OrganizationContributor{ID: member.ID, Name: OrganizationMemberName(member, member.ID == s.userID)},
	}

	summaries, err := DailySummaries(ctx, summaryService, member, from, to, nil, now)
	if err != nil {
		return result, err
	}
	var memberSeconds float64
	for _, summary := range summaries {
		seconds := summary.TotalTime().Seconds()
		if seconds == 0 {
			continue
		}
		memberSeconds += seconds
		result.activity = append(result.activity, OrganizationActivity{
			Date:       summary.FromTime.T().Format(time.DateOnly),
			MemberID:   member.ID,
			Seconds:    seconds,
			Projects:   summarySecondsByName(summary.Projects),
			Categories: summarySecondsByName(summary.Categories),
		})
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	if memberSeconds > 0 {
		percentage, err := summaryService.GetHeartbeatsWritePercentage(member.ID, from, to.Add(-time.Nanosecond), "")
		if err != nil {
			return result, err
		}
		result.activeSeconds = memberSeconds * (percentage / 100)
	}
	result.dailyLineChanges, err = DailyLineChanges(s.db.WithContext(ctx), member.ID, from, to, "")
	if err != nil {
		return result, err
	}
	for _, changes := range result.dailyLineChanges {
		result.contributor.LineChanges.add(changes)
	}
	return result, nil
}

func (org OrganizationView) ReportingRange(start, end string, now time.Time) (time.Time, time.Time, error) {
	location, err := time.LoadLocation(org.Timezone)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	if end == "" {
		end = now.In(location).Format(time.DateOnly)
	}
	last, err := time.Parse(time.DateOnly, end)
	if err != nil {
		return time.Time{}, time.Time{}, ErrOrganizationSummaryDates
	}
	if start == "" {
		start = last.AddDate(0, 0, -6).Format(time.DateOnly)
	}
	first, err := time.Parse(time.DateOnly, start)
	if err != nil || end < start {
		return time.Time{}, time.Time{}, ErrOrganizationSummaryDates
	}
	if last.After(first.AddDate(0, 0, 365)) {
		return time.Time{}, time.Time{}, ErrOrganizationSummaryRange
	}
	return reportingMidnight(first, location), reportingMidnight(last.AddDate(0, 0, 1), location), nil
}

func summarySecondsByName(items []*models.SummaryItem) map[string]float64 {
	values := make(map[string]float64, len(items))
	for _, item := range items {
		values[item.Key] += float64(item.Total)
	}
	return values
}

// Some time zones advance the clock at midnight, so the first instant of
// a calendar day can have a wall-clock time later than 00:00.
func reportingMidnight(date time.Time, location *time.Location) time.Time {
	year, month, day := date.Date()
	midnight := time.Date(year, month, day, 0, 0, 0, 0, location)
	noon := time.Date(year, month, day, 12, 0, 0, 0, location)
	transition, _ := noon.ZoneBounds()
	if midnight.Day() != day && transition.After(midnight) && !transition.After(noon) {
		return transition
	}
	return midnight
}
