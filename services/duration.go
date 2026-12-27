package services

import (
	"cmp"
	"slices"
	"time"

	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/models"
	summarytypes "github.com/muety/wakapi/types"
	"github.com/muety/wakapi/utils"
	"gorm.io/gorm"
)

type DurationService struct {
	heartbeatService IHeartbeatService
}

func NewDurationService(db *gorm.DB) *DurationService {
	return &DurationService{heartbeatService: NewHeartbeatService(db)}
}

const (
	UnknownValue    = "Unknown"
	SliceByProject  = "project"
	SliceByEntity   = "entity"
	SliceByLanguage = "language"
	SliceByOS       = "os"
	SliceByEditor   = "editor"
	SliceByCategory = "category"
	SliceByMachine  = "machine"
	SliceByFocus    = "focus"
)

var AllowedSliceBy = map[string]bool{
	SliceByProject: true, SliceByEntity: true, SliceByLanguage: true,
	SliceByOS: true, SliceByEditor: true, SliceByCategory: true, SliceByMachine: true,
	SliceByFocus: true,
}

// Get reads the window and any neighbors that could contribute to it
// in one query. A heartbeat farther away than the timeout cannot affect it.
func (srv *DurationService) Get(from, to time.Time, user *models.User, filters *models.Filters, options summarytypes.DurationOptions) (models.Durations, error) {
	timeout := options.Timeout
	if timeout == 0 {
		timeout = user.HeartbeatsTimeout()
	}
	heartbeats, err := srv.heartbeatService.GetAllWithin(from.Add(-timeout), to.Add(timeout), user)
	if err != nil {
		return nil, err
	}
	if options.WritesOnly {
		heartbeats = slices.DeleteFunc(heartbeats, func(h *models.Heartbeat) bool { return !h.IsWrite })
	}
	sortDurationHeartbeats(heartbeats)
	return attributedIntervals(heartbeats, from, to, timeout, user.ExcludeUnknownProjects, filters), nil
}

func sortDurationHeartbeats(heartbeats []*models.Heartbeat) {
	slices.SortFunc(heartbeats, func(a, b *models.Heartbeat) int {
		if order := a.Time.Compare(b.Time); order != 0 {
			return order
		}
		return cmp.Compare(a.ID, b.ID)
	})
}

func attributedIntervals(heartbeats []*models.Heartbeat, from, to time.Time, timeout time.Duration, excludeUnknownProjects bool, filters *models.Filters) models.Durations {
	intervals := make(models.Durations, 0)
	for i := 1; i < len(heartbeats); i++ {
		heartbeat := heartbeats[i-1]
		start, end := heartbeat.Time, heartbeats[i].Time
		if gap := end.Sub(start); gap <= 0 || gap >= timeout {
			continue
		}
		if end.After(to) {
			end = to
		}
		if start.Before(from) {
			start = from
		}
		if !end.After(start) || (excludeUnknownProjects && heartbeat.Project == "") {
			continue
		}

		interval := &models.Duration{
			Time:            models.CustomTime(start),
			Duration:        end.Sub(start),
			NumHeartbeats:   1,
			Project:         durationLabel(heartbeat.Project),
			Entity:          durationLabel(heartbeat.Entity),
			Language:        durationLabel(heartbeat.Language),
			Branch:          durationLabel(heartbeat.Branch),
			OperatingSystem: durationLabel(heartbeat.OperatingSystem),
			Editor:          durationLabel(heartbeat.Editor),
			Machine:         durationLabel(heartbeat.Machine),
			Category:        durationLabel(heartbeat.ActivityCategory()),
		}
		if filters != nil && (!filters.MatchDuration(interval) ||
			(filters.Branch.Exists() && !filters.Branch.MatchAny(heartbeat.Branch)) ||
			(filters.Entity.Exists() && !filters.Entity.MatchAny(heartbeat.Entity))) {
			continue
		}
		intervals = append(intervals, interval)
	}
	return intervals
}

func durationLabel(value string) string {
	if value == "" {
		return UnknownValue
	}
	return value
}

// ProjectDurations coalesces touching intervals with the same project
// and visible slice value. Summary aggregation uses the original intervals.
func ProjectDurations(intervals models.Durations, sliceBy string) models.Durations {
	blocks := make(models.Durations, 0)
	for _, interval := range intervals {
		block := &models.Duration{
			Time: interval.Time, Duration: interval.Duration,
			Project: interval.Project,
		}
		switch sliceBy {
		case SliceByEntity, SliceByFocus:
			*block = *interval
		case SliceByLanguage:
			block.Language = interval.Language
		case SliceByOS:
			block.OperatingSystem = interval.OperatingSystem
		case SliceByEditor:
			block.Editor = interval.Editor
		case SliceByCategory:
			block.Category = interval.Category
		case SliceByMachine:
			block.Machine = interval.Machine
		}
		if last := blocks.Last(); last != nil && last.Time.T().Add(last.Duration).Equal(block.Time.T()) && sameDurationSlice(last, block) {
			last.Duration += block.Duration
			continue
		}
		blocks = append(blocks, block)
	}
	return blocks
}

func sameDurationSlice(a, b *models.Duration) bool {
	return a.Project == b.Project && a.Entity == b.Entity && a.Language == b.Language && a.Branch == b.Branch &&
		a.OperatingSystem == b.OperatingSystem && a.Editor == b.Editor && a.Category == b.Category && a.Machine == b.Machine
}

// GetIntervalTotal computes the total coding time for a given interval using day-by-day
// calculation. This is the canonical method for computing accurate totals, used by both
// the leaderboard and weekly email reports. It excludes "Unknown" language (browser time)
// to match the leaderboard computation.
func (srv *DurationService) GetIntervalTotal(from, to time.Time, user *models.User) (time.Duration, error) {
	dayIntervals := utils.SplitRangeByDays(from, to)
	var total time.Duration

	for _, day := range dayIntervals {
		durations, err := srv.Get(day.Start, day.End, user, nil, summarytypes.DurationOptions{})
		if err != nil {
			config.Log().Warn("failed to compute daily durations", "userID", user.ID, "from", day.Start, "to", day.End, "error", err)
			continue
		}
		for _, d := range durations {
			// exclude unknown language (chrome-wakatime browsing time)
			if d.Language != models.UnknownSummaryKey {
				total += d.Duration
			}
		}
	}

	return total, nil
}
