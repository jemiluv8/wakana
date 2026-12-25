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
		{Time: models.CustomTime(start), Entity: "example.com", Type: "domain"},
		{Time: models.CustomTime(start.Add(time.Minute)), Entity: "example.com", Type: "domain", Category: " Writing Docs "},
		{Time: models.CustomTime(start.Add(2 * time.Minute)), Entity: "Terminal", Type: "app"},
		{Time: models.CustomTime(start.Add(3 * time.Minute)), Entity: "Terminal", Type: "app"},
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
