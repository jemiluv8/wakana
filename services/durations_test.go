package services

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/duke-git/lancet/v2/datetime"
	"github.com/muety/wakapi/models"
	"github.com/stretchr/testify/assert"
)

/**
 * Snapshot testing for durations computation algorithm
**/

//go:embed testData/heartbeats.json
var testDataJSON []byte

//go:embed testData/activity_category_heartbeats.json
var activityCategoryHeartbeats []byte

//go:embed testData/durations_snapshot.json
var durationSnapshot []byte

//go:embed testData/yesterdays_last_heartbeat.json
var lastHeartbeatFromYesterday []byte

//go:embed testData/tomorrows_first_heartbeat.json
var tomorrowsFirstHeartbeat []byte

func loadJSON[T any](t *testing.T, data []byte) T {
	var result T
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}
	return result
}

var user = &models.User{
	ExcludeUnknownProjects: false,
	HeartbeatsTimeoutSec:   900,
	Location:               "Local",
}

func TestDurationsWithOverlappingFirstLastHeartbeat(t *testing.T) {
	data := loadJSON[[]*models.Heartbeat](t, testDataJSON)
	snapshot := loadJSON[*models.DurationResult](t, durationSnapshot)

	if len(data) == 0 {
		t.Errorf("Expected heartbeats length to be greater than 0, got 0")
	}

	start, _ := time.Parse(time.RFC3339Nano, "2025-04-14T00:04:05Z")
	timezone := time.UTC

	rangeFrom, rangeTo := datetime.BeginOfDay(start.In(timezone)), datetime.EndOfDay(start.In(timezone))

	yesterdaysLastHeartbeat := loadJSON[*models.Heartbeat](t, lastHeartbeatFromYesterday)
	firsttHeartbeatFromTomorrow := loadJSON[*models.Heartbeat](t, tomorrowsFirstHeartbeat)

	args := models.ProcessHeartbeatsArgs{
		Heartbeats:             data,
		Start:                  rangeFrom,
		End:                    rangeTo,
		User:                   user,
		LastHeartbeatYesterday: yesterdaysLastHeartbeat,
		FirstHeartbeatTomorrow: firsttHeartbeatFromTomorrow,
		SliceBy:                "project",
	}

	result, err := ProcessHeartbeats(args)
	var expectedSeconds = snapshot.GrandTotal.TotalSeconds
	var actualSeconds = result.GrandTotal.TotalSeconds

	assert.Equal(t, err, nil, "Heartbeat processing must succeed")
	assert.Equal(t, actualSeconds, expectedSeconds, fmt.Sprintf("Expected %f got %f", expectedSeconds, actualSeconds))
	assert.Equal(t, result.Start, rangeFrom, "start date check")
	assert.Equal(t, result.End, rangeTo, "end date check")
}

func TestEntityDurationsPreserveActivityCategories(t *testing.T) {
	// Consecutive heartbeats from the December 23 capture. Entity names and the
	// starting timestamp were replaced, preserving the gaps and category changes.
	heartbeats := loadJSON[[]*models.Heartbeat](t, activityCategoryHeartbeats)
	start := time.Unix(86400, 0).UTC()

	blocks := MakeHeartbeatDurations(models.ProcessHeartbeatsArgs{
		Heartbeats: heartbeats,
		Start:      start,
		End:        start.Add(time.Hour),
		User:       user,
		SliceBy:    SliceByEntity,
	})

	totals := make(map[string]time.Duration)
	for _, block := range blocks {
		totals[block.Category] += block.Duration
	}
	for category, total := range totals {
		totals[category] = total.Round(time.Microsecond)
	}
	assert.Equal(t, map[string]time.Duration{
		"coding":       80_893_373 * time.Microsecond,
		"ai coding":    247_690_871 * time.Microsecond,
		"writing docs": 142_546_756 * time.Microsecond,
	}, totals)
}

func TestEntityDurationsClassifyBrowsing(t *testing.T) {
	start := time.Unix(86400, 0).UTC()
	blocks := MakeHeartbeatDurations(models.ProcessHeartbeatsArgs{
		Heartbeats: []*models.Heartbeat{
			{Time: models.CustomTime(start), Entity: "example.com", Type: "domain"},
			{Time: models.CustomTime(start.Add(time.Minute)), Entity: "example.com", Type: "domain", Category: " Writing Docs "},
			{Time: models.CustomTime(start.Add(2 * time.Minute)), Entity: "Terminal", Type: "app"},
			{Time: models.CustomTime(start.Add(3 * time.Minute)), Entity: "Terminal", Type: "app"},
		},
		Start:   start,
		End:     start.Add(time.Hour),
		User:    user,
		SliceBy: SliceByEntity,
	})

	totals := make(map[string]time.Duration)
	for _, block := range blocks {
		totals[block.Category] += block.Duration
	}
	assert.Equal(t, map[string]time.Duration{
		"browsing":     time.Minute,
		"writing docs": time.Minute,
		"coding":       time.Minute,
	}, totals)
}

func TestFocusDurationsPreserveBranchAndEditorChanges(t *testing.T) {
	start := time.Date(2026, 12, 23, 23, 56, 0, 0, time.UTC)
	heartbeats := make([]*models.Heartbeat, 0, 4)
	for i, context := range []struct{ branch, editor string }{
		{"main", "VS Code"},
		{"main", "VS Code"},
		{"feature", "VS Code"},
		{"feature", "Terminal"},
	} {
		heartbeats = append(heartbeats, &models.Heartbeat{
			Time:    models.CustomTime(start.Add(time.Duration(i) * time.Minute)),
			Project: "wakana", Entity: "duration.go", Category: "coding",
			Branch: context.branch, Editor: context.editor,
		})
	}
	tomorrow := *heartbeats[3]
	tomorrow.Time = models.CustomTime(start.Add(4 * time.Minute))
	tomorrow.Branch = "main"
	blocks := MakeHeartbeatDurations(models.ProcessHeartbeatsArgs{
		Heartbeats: heartbeats, User: user, SliceBy: SliceByFocus,
		Start: start.Add(-time.Hour), End: tomorrow.Time.T().Add(-time.Nanosecond),
		FirstHeartbeatTomorrow: &tomorrow,
	})

	if !assert.Len(t, blocks, 3) {
		return
	}
	assert.Equal(t, "main", blocks[0].Branch)
	assert.Equal(t, 120.0, blocks[0].DurationSecs)
	assert.Equal(t, "feature", blocks[1].Branch)
	assert.Equal(t, 60.0, blocks[1].DurationSecs)
	assert.Equal(t, "Terminal", blocks[2].Editor)
	assert.Zero(t, blocks[2].DurationSecs)
}

func TestHeartbeatsLength(t *testing.T) {
	data := loadJSON[[]*models.Heartbeat](t, testDataJSON)

	if len(data) == 0 {
		t.Errorf("Expected heartbeats length to be greater than 0, got 0")
	}

	start, _ := time.Parse(time.RFC3339Nano, "2025-04-14T00:04:05Z")
	timezone := time.UTC

	rangeFrom, rangeTo := datetime.BeginOfDay(start.In(timezone)), datetime.EndOfDay(start.In(timezone))

	args := models.ProcessHeartbeatsArgs{
		Heartbeats:             data,
		Start:                  rangeFrom,
		End:                    rangeTo,
		User:                   user,
		LastHeartbeatYesterday: nil,
		FirstHeartbeatTomorrow: nil,
		SliceBy:                "project",
	}

	result, err := ProcessHeartbeats(args)

	var totalSeconds float64 = 38079

	assert.Equal(t, err, nil, "Expected process heartbeat to not return an error")
	assert.Equal(t, result.GrandTotal.TotalSeconds, totalSeconds, fmt.Sprintf("Total seconds computation must equal %f", totalSeconds))
	assert.Equal(t, result.Start, rangeFrom, "start date check")
	assert.Equal(t, result.End, rangeTo, "end date check")
}
