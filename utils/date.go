package utils

import (
	"strings"
	"time"

	"github.com/duke-git/lancet/v2/datetime"
)

// Interval represents a time range with start and end times
type Interval struct {
	Start time.Time
	End   time.Time
}

func MustParseTime(layout, value string) time.Time {
	t, _ := time.Parse(layout, value)
	return t
}

func BeginOfToday(tz *time.Location) time.Time {
	return datetime.BeginOfDay(time.Now().In(tz))
}

func BeginOfThisWeek(tz *time.Location) time.Time {
	return datetime.BeginOfWeek(time.Now().In(tz), time.Monday)
}

func BeginOfThisMonth(tz *time.Location) time.Time {
	return datetime.BeginOfMonth(time.Now().In(tz))
}

func BeginOfThisYear(tz *time.Location) time.Time {
	return datetime.BeginOfYear(time.Now().In(tz))
}

// CeilDate rounds date up to the start of next day if date is not already a start (00:00:00)
func CeilDate(date time.Time) time.Time {
	floored := datetime.BeginOfDay(date)
	if floored == date {
		return floored
	}
	return floored.AddDate(0, 0, 1)
}

// ReportingMidnight maps the given calendar date to its start in location.
// If clocks advance at midnight, the day starts at the transition instead.
func ReportingMidnight(date time.Time, location *time.Location) time.Time {
	year, month, day := date.Date()
	midnight := time.Date(year, month, day, 0, 0, 0, 0, location)
	noon := time.Date(year, month, day, 12, 0, 0, 0, location)
	transition, _ := noon.ZoneBounds()
	if midnight.Day() != day && transition.After(midnight) && !transition.After(noon) {
		return transition
	}
	return midnight
}

// SplitRangeByDays splits the range at calendar day boundaries in from's time zone.
func SplitRangeByDays(from time.Time, to time.Time) []*Interval {
	intervals := make([]*Interval, 0)
	location := from.Location()
	year, month, day := from.Date()
	// Advance calendar dates in UTC so a skipped local midnight cannot repeat a date.
	date := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	for start := from; start.Before(to); {
		date = date.AddDate(0, 0, 1)
		end := ReportingMidnight(date, location)
		if !end.After(start) {
			continue
		}
		if end.After(to) {
			end = to
		}
		intervals = append(intervals, &Interval{Start: start, End: end})
		start = end
	}
	return intervals
}

// LocalTZOffset returns the time difference between server local time and UTC
func LocalTZOffset() time.Duration {
	_, offset := time.Now().Zone()
	return time.Duration(offset * int(time.Second))
}

func ParseWeekday(s string) time.Weekday {
	switch strings.ToLower(s) {
	case "mon", strings.ToLower(time.Monday.String()):
		return time.Monday
	case "tue", strings.ToLower(time.Tuesday.String()):
		return time.Tuesday
	case "wed", strings.ToLower(time.Wednesday.String()):
		return time.Wednesday
	case "thu", strings.ToLower(time.Thursday.String()):
		return time.Thursday
	case "fri", strings.ToLower(time.Friday.String()):
		return time.Friday
	case "sat", strings.ToLower(time.Saturday.String()):
		return time.Saturday
	case "sun", strings.ToLower(time.Sunday.String()):
		return time.Sunday
	}
	return time.Monday
}
