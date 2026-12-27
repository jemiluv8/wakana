package services

import (
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/muety/wakapi/models"
	"github.com/muety/wakapi/repositories"
)

type OrganizationContributor struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type OrganizationActivity struct {
	Date     string  `json:"date"`
	MemberID string  `json:"member_id"`
	Project  string  `json:"project"`
	Category string  `json:"category"`
	Seconds  float64 `json:"seconds"`
}

var (
	ErrOrganizationSummaryDates = errors.New("start and end must be ordered YYYY-MM-DD dates")
	ErrOrganizationSummaryRange = errors.New("select up to 366 days")
)

type OrganizationSummary struct {
	Start          string                    `json:"start"`
	End            string                    `json:"end"`
	Organization   OrganizationView          `json:"organization"`
	Contributors   []OrganizationContributor `json:"contributors"`
	Activity       []OrganizationActivity    `json:"activity"`
	ActiveSeconds  float64                   `json:"active_seconds"`
	AIAdditions    int64                     `json:"ai_additions"`
	HumanAdditions int64                     `json:"human_additions"`
}

func (s *OrganizationService) Summary(slug, start, end string, now time.Time) (OrganizationSummary, error) {
	result := OrganizationSummary{
		Contributors: []OrganizationContributor{},
		Activity:     []OrganizationActivity{},
	}
	org, err := s.Get(slug)
	if err != nil {
		return result, err
	}
	result.Organization = org
	location, err := time.LoadLocation(org.Timezone)
	if err != nil {
		return result, err
	}
	if end == "" {
		end = now.In(location).Format(time.DateOnly)
	}
	last, err := time.Parse(time.DateOnly, end)
	if err != nil {
		return result, ErrOrganizationSummaryDates
	}
	if start == "" {
		start = last.AddDate(0, 0, -6).Format(time.DateOnly)
	}
	first, err := time.Parse(time.DateOnly, start)
	if err != nil || end < start {
		return result, ErrOrganizationSummaryDates
	}
	if last.After(first.AddDate(0, 0, 365)) {
		return result, ErrOrganizationSummaryRange
	}
	from := reportingMidnight(first, location)
	to := reportingMidnight(last.AddDate(0, 0, 1), location)
	result.Start, result.End = start, end

	var members []models.User
	err = s.db.Model(&models.User{}).
		Select("users.id, users.name, users.username, users.heartbeats_timeout_sec, users.exclude_unknown_projects").
		Joins("JOIN organization_members AS m ON m.user_id = users.id").
		Where("m.organization_id = ?", org.ID).
		Where("EXISTS (SELECT 1 FROM organization_members AS viewer WHERE viewer.organization_id = m.organization_id AND viewer.user_id = ?)", s.userID).
		Order("users.id").Scan(&members).Error
	if err != nil {
		return result, err
	}

	heartbeatsRepo := repositories.NewHeartbeatRepository(s.db)
	for _, member := range members {
		name := strings.TrimSpace(member.Name)
		if name == "" {
			name = strings.TrimSpace(member.Username)
		}
		if member.ID == s.userID {
			if name == "" {
				name = "You"
			}
		}
		if name == "" {
			name = "Member"
		}
		result.Contributors = append(result.Contributors, OrganizationContributor{ID: member.ID, Name: name})

		timeout := member.HeartbeatsTimeout()
		heartbeats, err := heartbeatsRepo.GetAllWithin(from.Add(-timeout).UTC(), to.Add(timeout).UTC(), &member)
		if err != nil {
			return result, err
		}

		var count, writes int
		for _, heartbeat := range heartbeats {
			if heartbeat.Time.Before(from) || !heartbeat.Time.Before(to) {
				continue
			}
			if member.ExcludeUnknownProjects && heartbeat.Project == "" {
				continue
			}
			count++
			if heartbeat.IsWrite {
				writes++
			}
			if heartbeat.AILineChanges != nil {
				result.AIAdditions += int64(max(0, *heartbeat.AILineChanges))
			}
			if heartbeat.HumanLineChanges != nil {
				result.HumanAdditions += int64(max(0, *heartbeat.HumanLineChanges))
			}
		}

		type activityKey struct{ date, project, category string }
		totals := make(map[activityKey]time.Duration)
		var total time.Duration
		sortDurationHeartbeats(heartbeats)
		for _, interval := range attributedIntervals(heartbeats, from, to, timeout, member.ExcludeUnknownProjects, nil) {
			start := interval.Time.T().In(from.Location())
			end := start.Add(interval.Duration)
			key := activityKey{start.Format(time.DateOnly), interval.Project, interval.Category}
			if endDate := end.Format(time.DateOnly); endDate != key.date {
				year, month, day := end.Date()
				midnight := time.Date(year, month, day, 0, 0, 0, 0, end.Location())
				// A zone offset change can skip midnight entirely.
				if midnight.Format(time.DateOnly) != endDate {
					midnight, _ = end.ZoneBounds()
				}
				if midnight.After(start) && midnight.Before(end) {
					totals[key] += midnight.Sub(start)
					key.date = endDate
					start = midnight
				}
			}
			totals[key] += end.Sub(start)
			total += interval.Duration
		}
		// Match the personal dashboard’s write-ratio estimate per contributor.
		if count > 0 {
			result.ActiveSeconds += total.Seconds() * float64(writes) / float64(count)
		}

		for key, duration := range totals {
			result.Activity = append(result.Activity, OrganizationActivity{
				Date: key.date, MemberID: member.ID, Project: key.project,
				Category: key.category, Seconds: duration.Seconds(),
			})
		}
	}
	slices.SortFunc(result.Activity, func(a, b OrganizationActivity) int {
		if order := strings.Compare(a.Date, b.Date); order != 0 {
			return order
		}
		if order := strings.Compare(a.MemberID, b.MemberID); order != 0 {
			return order
		}
		if order := strings.Compare(a.Project, b.Project); order != 0 {
			return order
		}
		return strings.Compare(a.Category, b.Category)
	})
	return result, nil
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
