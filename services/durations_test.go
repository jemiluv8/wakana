package services

import (
	_ "embed"
	"encoding/json"
	"testing"
	"time"

	"github.com/muety/wakapi/models"
	"github.com/stretchr/testify/assert"
)

/**
 * Snapshot testing for durations computation algorithm
**/

//go:embed testData/activity_category_heartbeats.json
var activityCategoryHeartbeats []byte

func loadJSON[T any](t *testing.T, data []byte) T {
	var result T
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}
	return result
}

func TestEntityDurationsPreserveActivityCategories(t *testing.T) {
	// Consecutive heartbeats from the December 23 capture. Entity names and the
	// starting timestamp were replaced, preserving the gaps and category changes.
	heartbeats := loadJSON[[]*models.Heartbeat](t, activityCategoryHeartbeats)
	start := time.Unix(86400, 0).UTC()

	blocks := attributedIntervals(heartbeats, start, start.Add(time.Hour), 15*time.Minute, false, nil)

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
	heartbeats := []*models.Heartbeat{
		{Time: start, Entity: "example.com", Type: "domain"},
		{Time: start.Add(time.Minute), Entity: "example.com", Type: "domain", Category: " Writing Docs "},
		{Time: start.Add(2 * time.Minute), Entity: "Terminal", Type: "app"},
		{Time: start.Add(3 * time.Minute), Entity: "Terminal", Type: "app"},
	}
	blocks := attributedIntervals(heartbeats, start, start.Add(time.Hour), 15*time.Minute, false, nil)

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
	heartbeats := make([]*models.Heartbeat, 0, 5)
	for i, context := range []struct{ branch, editor string }{
		{"main", "VS Code"},
		{"main", "VS Code"},
		{"feature", "VS Code"},
		{"feature", "Terminal"},
		{"main", "Terminal"},
	} {
		heartbeats = append(heartbeats, &models.Heartbeat{
			Time:    start.Add(time.Duration(i) * time.Minute),
			Project: "wakana", Entity: "duration.go", Category: "coding",
			Branch: context.branch, Editor: context.editor,
		})
	}
	intervals := attributedIntervals(heartbeats, start, start.Add(4*time.Minute), 15*time.Minute, false, nil)
	blocks := ProjectDurations(intervals, SliceByFocus)
	if !assert.Len(t, blocks, 3) {
		return
	}
	assert.Equal(t, "main", blocks[0].Branch)
	assert.Equal(t, 2*time.Minute, blocks[0].Duration)
	assert.Equal(t, "feature", blocks[1].Branch)
	assert.Equal(t, "VS Code", blocks[1].Editor)
	assert.Equal(t, time.Minute, blocks[1].Duration)
	assert.Equal(t, "feature", blocks[2].Branch)
	assert.Equal(t, "Terminal", blocks[2].Editor)
	assert.Equal(t, time.Minute, blocks[2].Duration)
}
