package models

import (
	"encoding/json"
	"testing"
	"time"
)

func TestDurationMarshalJSON(t *testing.T) {
	now := time.Unix(1_700_000_000, 250_000_000)
	d := &Duration{
		UserID:   "test-user",
		Time:     CustomTime(now),
		Duration: time.Hour + 500*time.Millisecond,
		Project:  "test-project",
	}

	data, err := json.Marshal(d)
	if err != nil {
		t.Fatalf("Failed to marshal Duration: %v", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	// Check that time is a Unix timestamp (number)
	timeVal, ok := result["time"].(float64)
	if !ok {
		t.Errorf("Expected time to be a float64 (Unix timestamp), got %T: %v", result["time"], result["time"])
	}

	expectedTime := 1_700_000_000.25
	if timeVal != expectedTime {
		t.Errorf("Expected time to be %f, got %f", expectedTime, timeVal)
	}

	// Check that other fields are present
	if result["project"] != "test-project" {
		t.Errorf("Expected project to be 'test-project', got %v", result["project"])
	}

	if result["duration"] != 3600.5 {
		t.Errorf("Expected duration to be 3600.5, got %v", result["duration"])
	}
}
