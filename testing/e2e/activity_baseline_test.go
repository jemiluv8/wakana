//go:build e2e

package e2e

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/muety/wakapi/models"
	"github.com/stretchr/testify/require"
)

const activityCaptureName = "payloads.ndjson"
const activitySnapshotName = "activity.current.json"

type activitySnapshot struct {
	SourceSHA256     string                   `json:"source_sha256"`
	SourceBytes      int                      `json:"source_bytes"`
	Batches          int                      `json:"batches"`
	BlankLines       int                      `json:"blank_lines"`
	Submitted        int                      `json:"submitted_heartbeats"`
	Accepted         int                      `json:"heartbeats_in_accepted_batches"`
	Rejected         []activityRejection      `json:"rejected_batches"`
	Stored           int                      `json:"stored_heartbeats"`
	FirstHeartbeatAt time.Time                `json:"first_heartbeat_at"`
	LastHeartbeatAt  time.Time                `json:"last_heartbeat_at"`
	Timezone         string                   `json:"timezone"`
	TimeoutSeconds   int                      `json:"heartbeat_timeout_seconds"`
	Periods          []activityBaselinePeriod `json:"periods"`
	Days             []activityBaselineDay    `json:"days"`
}

type activityRejection struct {
	Line       int    `json:"line"`
	Heartbeats int    `json:"heartbeats"`
	Status     int    `json:"status"`
	Message    string `json:"message"`
}

type activityBaselineDay struct {
	Date                    string          `json:"date"`
	Stored                  int             `json:"stored_heartbeats"`
	IntervalCount           int             `json:"interval_count"`
	DurationTotalSeconds    float64         `json:"duration_total_seconds"`
	SerializedIntervalTotal float64         `json:"serialized_interval_total_seconds"`
	SummaryTotalSeconds     float64         `json:"summary_total_seconds"`
	Heartbeats              json.RawMessage `json:"heartbeat_response"`
	Intervals               json.RawMessage `json:"duration_response"`
	Summary                 json.RawMessage `json:"summary_response"`
}

type activityBaselinePeriod struct {
	Name                    string          `json:"name"`
	From                    string          `json:"from"`
	Through                 string          `json:"through"`
	Stored                  int             `json:"stored_heartbeats"`
	IntervalCount           int             `json:"interval_count"`
	DailyDurationTotal      float64         `json:"daily_duration_total_seconds"`
	SerializedIntervalTotal float64         `json:"serialized_interval_total_seconds"`
	DailySummaryTotal       float64         `json:"daily_summary_total_seconds"`
	SummaryTotalSeconds     float64         `json:"range_summary_total_seconds"`
	Summary                 json.RawMessage `json:"range_summary_response"`
}

func TestActivityBaseline(t *testing.T) {
	dir := os.Getenv("WAKANA_E2E_ACTIVITY_BASELINE")
	if dir == "" {
		t.Skip("set WAKANA_E2E_ACTIVITY_BASELINE to a private activity fixture directory")
	}
	source := os.Getenv("WAKANA_E2E_ACTIVITY_RECORD_FROM")
	capturePath := filepath.Join(dir, activityCaptureName)
	snapshotPath := filepath.Join(dir, activitySnapshotName)

	var capture, expected []byte
	if source != "" {
		_, err := os.Stat(dir)
		require.True(t, os.IsNotExist(err), "record into a new directory so existing baselines remain fixed")
		capture = sanitizeActivityCapture(t, freezeActivityInput(t, source))
	} else {
		var err error
		capture, err = os.ReadFile(capturePath)
		require.NoError(t, err)
		expected, err = os.ReadFile(snapshotPath)
		if !os.IsNotExist(err) {
			require.NoError(t, err)
		}
	}

	snapshot := activitySnapshot{
		SourceSHA256: fmt.Sprintf("%x", sha256.Sum256(capture)),
		SourceBytes:  len(capture),
		Timezone:     "UTC",
	}
	reference := loadActivityReference(t, "activity-precise.snapshot.json")
	matchesReference := snapshot.SourceSHA256 == reference.CaptureSHA256
	if source == "" && expected == nil {
		require.True(t, matchesReference, "no current snapshot exists for this capture digest")
	}
	if expected != nil {
		var pinned activitySnapshot
		require.NoError(t, json.Unmarshal(expected, &pinned))
		require.Equal(t, pinned.SourceSHA256, snapshot.SourceSHA256, "the frozen input must match the recorded baseline")
	}

	// Preserve historical event times. The live upload age limit would reject
	// part of the capture while replaying against a server running today.
	client, db, _ := startAPI(t, nil, "WAKAPI_HEARTBEAT_MAX_AGE=876000h", "WAKAPI_DB_MAX_CONNECTIONS=1")
	client.Timeout = 15 * time.Second
	userID, key := registerHeartbeatUser(t, client, "activity-baseline@example.test")
	replayActivity(t, client, key, capture, &snapshot)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := db.QueryRow(ctx, `SELECT count(*), min(time), max(time)
		FROM heartbeats WHERE user_id = $1`, userID).
		Scan(&snapshot.Stored, &snapshot.FirstHeartbeatAt, &snapshot.LastHeartbeatAt)
	require.NoError(t, err)
	require.Positive(t, snapshot.Stored)
	var location string
	err = db.QueryRow(ctx, `SELECT heartbeats_timeout_sec, location FROM users WHERE id = $1`, userID).
		Scan(&snapshot.TimeoutSeconds, &location)
	require.NoError(t, err)
	snapshot.TimeoutSeconds = int((&models.User{HeartbeatsTimeoutSec: snapshot.TimeoutSeconds}).HeartbeatsTimeout().Seconds())
	snapshot.Timezone = (&models.User{Location: location}).TZ().String()
	// The server runs in UTC, so an unset location and an explicit UTC value
	// resolve to the same dates.
	if snapshot.Timezone == "Local" {
		snapshot.Timezone = "UTC"
	}

	rows, err := db.Query(ctx, `SELECT time::date::text, count(*)
		FROM heartbeats WHERE user_id = $1 GROUP BY time::date ORDER BY time::date`, userID)
	require.NoError(t, err)
	for rows.Next() {
		var day activityBaselineDay
		require.NoError(t, rows.Scan(&day.Date, &day.Stored))
		snapshot.Days = append(snapshot.Days, day)
	}
	rows.Close()
	require.NoError(t, rows.Err())

	for i := range snapshot.Days {
		readActivityDay(t, client, key, &snapshot.Days[i])
	}
	var selected string
	if matchesReference {
		selected = reference.Periods[0].From
	}
	snapshot.Periods = activityPeriods(t, client, key, snapshot.Days, selected)
	if matchesReference {
		compareActivitySnapshots(t, snapshot, reference)
	}
	t.Logf("replayed %d requests with %d heartbeats, rejected %d batches, stored %d on %d UTC dates (latest %s)",
		snapshot.Batches, snapshot.Submitted, len(snapshot.Rejected), snapshot.Stored, len(snapshot.Days),
		snapshot.LastHeartbeatAt.UTC().Format(time.RFC3339Nano))
	for _, period := range snapshot.Periods {
		t.Logf("%s %s to %s: daily durations %.0fs, range summary %.0fs", period.Name,
			period.From, period.Through, period.DailyDurationTotal, period.SummaryTotalSeconds)
	}

	actual, err := json.MarshalIndent(snapshot, "", "  ")
	require.NoError(t, err)
	actual = append(actual, '\n')
	if source == "" {
		if expected != nil && !bytes.Equal(expected, actual) {
			// Keep the diff local. It contains paths and other activity details.
			diffPath := filepath.Join(dir, "activity.actual.json")
			require.NoError(t, os.WriteFile(diffPath, actual, 0600))
			t.Fatalf("activity differs from %s; compare with %s", snapshotPath, diffPath)
		}

		return
	}
	require.NoError(t, os.MkdirAll(filepath.Dir(dir), 0700))
	require.NoError(t, os.Mkdir(dir, 0700))
	require.NoError(t, os.WriteFile(capturePath, capture, 0600))
	require.NoError(t, os.WriteFile(snapshotPath, actual, 0600))
	t.Logf("saved static input and expected activity to %s", dir)
}

type activityReferencePeriod struct {
	Name            string  `json:"name"`
	From            string  `json:"from"`
	Through         string  `json:"through"`
	Intervals       int     `json:"interval_count"`
	DurationSeconds float64 `json:"serialized_interval_total_seconds"`
	SummarySeconds  float64 `json:"observed_summary_total_seconds"`
}

type activityReference struct {
	CaptureSHA256  string                    `json:"capture_sha256"`
	Stored         int                       `json:"stored_heartbeats"`
	TimeoutSeconds int                       `json:"heartbeat_timeout_seconds"`
	Periods        []activityReferencePeriod `json:"periods"`
}

func loadActivityReference(t *testing.T, name string) activityReference {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	require.NoError(t, err)
	var reference activityReference
	require.NoError(t, json.Unmarshal(data, &reference))
	require.Len(t, reference.Periods, 3)
	return reference
}

func compareActivitySnapshots(t *testing.T, actual activitySnapshot, reference activityReference) {
	t.Helper()
	oldDurations := loadActivityReference(t, "activity-durations.snapshot.json")
	oldTotals := loadActivityReference(t, "activity-totals.snapshot.json")
	require.Equal(t, reference.CaptureSHA256, oldDurations.CaptureSHA256)
	require.Equal(t, reference.CaptureSHA256, oldTotals.CaptureSHA256)
	require.Equal(t, reference.Stored, actual.Stored)
	require.Empty(t, actual.Rejected)
	require.Equal(t, reference.TimeoutSeconds, actual.TimeoutSeconds)
	require.Len(t, actual.Periods, len(reference.Periods))
	for i, period := range actual.Periods {
		expected := reference.Periods[i]
		require.Equal(t, expected.Name, period.Name)
		require.Equal(t, expected.From, period.From)
		require.Equal(t, expected.Through, period.Through)
		require.Equal(t, expected.Intervals, period.IntervalCount)
		require.Equal(t, expected.DurationSeconds, period.SerializedIntervalTotal)
		require.Equal(t, expected.SummarySeconds, period.SummaryTotalSeconds)

		oldDuration, oldTotal := oldDurations.Periods[i], oldTotals.Periods[i]
		require.Equal(t, expected.From, oldDuration.From)
		require.Equal(t, expected.Through, oldDuration.Through)
		require.Equal(t, expected.From, oldTotal.From)
		require.Equal(t, expected.Through, oldTotal.Through)
		t.Logf("%s %s to %s: duration row sum %.3fs → %.3fs, range summary %.0fs → %.0fs",
			period.Name, period.From, period.Through, oldDuration.DurationSeconds, period.SerializedIntervalTotal,
			oldTotal.SummarySeconds, period.SummaryTotalSeconds)
	}
}

func freezeActivityInput(t *testing.T, source string) []byte {
	t.Helper()
	file, err := os.Open(source)
	require.NoError(t, err)
	defer file.Close()
	info, err := file.Stat()
	require.NoError(t, err)
	data, err := io.ReadAll(io.LimitReader(file, info.Size()))
	require.NoError(t, err)
	require.Equal(t, info.Size(), int64(len(data)), "source changed while taking a snapshot")
	end := bytes.LastIndexByte(data, '\n')
	require.NotEqual(t, -1, end, "source contains no complete NDJSON lines")
	if end+1 < len(data) {
		t.Logf("left out %d trailing bytes from an unfinished capture line", len(data)-end-1)
	}
	return data[:end+1]
}

func replayActivity(t *testing.T, client *http.Client, key string, capture []byte, snapshot *activitySnapshot) {
	t.Helper()
	scanner := bufio.NewScanner(bytes.NewReader(capture))
	scanner.Buffer(make([]byte, 64*1024), len(capture))
	for line := 1; scanner.Scan(); line++ {
		payload := bytes.TrimSpace(scanner.Bytes())
		if len(payload) == 0 {
			snapshot.BlankLines++
			continue
		}
		var batch []json.RawMessage
		require.NoError(t, json.Unmarshal(payload, &batch), "capture line %d", line)
		require.NotEmpty(t, batch, "capture line %d", line)
		req := newHeartbeatRequest(t, http.MethodPost, bulkHeartbeatPath, key, string(payload))
		response, err := client.Do(req)
		require.NoError(t, err, "capture line %d", line)
		result, err := io.ReadAll(response.Body)
		response.Body.Close()
		require.NoError(t, err, "capture line %d", line)
		switch response.StatusCode {
		case http.StatusCreated:
			requireHeartbeatResponses(t, result, len(batch))
			snapshot.Accepted += len(batch)
		case http.StatusBadRequest, http.StatusInternalServerError:
			snapshot.Rejected = append(snapshot.Rejected, activityRejection{
				Line: line, Heartbeats: len(batch), Status: response.StatusCode, Message: strings.TrimSpace(string(result)),
			})
		default:
			t.Fatalf("unexpected status %d at capture line %d", response.StatusCode, line)
		}
		snapshot.Batches++
		snapshot.Submitted += len(batch)
	}
	require.NoError(t, scanner.Err())
}

func readActivityDay(t *testing.T, client *http.Client, key string, day *activityBaselineDay) {
	t.Helper()
	query := "?date=" + day.Date
	_, rawHeartbeats := heartbeatRequest(t, client, http.MethodGet, readHeartbeatPath+query, key, "", http.StatusOK)

	var heartbeats map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(rawHeartbeats, &heartbeats))
	var events []map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(heartbeats["data"], &events))
	require.Len(t, events, day.Stored, "stored heartbeat count for %s", day.Date)
	type snapshotEvent struct {
		time float64
		data string
	}
	ordered := make([]snapshotEvent, 0, len(events))
	for _, event := range events {
		// These values depend on the replay database or wall clock.
		delete(event, "id")
		delete(event, "user_id")
		delete(event, "created_at")
		stamp, err := strconv.ParseFloat(string(event["time"]), 64)
		require.NoError(t, err, "heartbeat timestamp on %s", day.Date)
		ordered = append(ordered, snapshotEvent{time: stamp, data: authJSON(t, event)})
	}
	// The API time is in whole seconds, so the order among rows at the same
	// visible timestamp can differ between otherwise identical replays.
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].time != ordered[j].time {
			return ordered[i].time < ordered[j].time
		}
		return ordered[i].data < ordered[j].data
	})
	normalized := make([]json.RawMessage, 0, len(ordered))
	for _, event := range ordered {
		normalized = append(normalized, json.RawMessage(event.data))
	}
	heartbeats["data"] = json.RawMessage(authJSON(t, normalized))
	day.Heartbeats = json.RawMessage(authJSON(t, heartbeats))

	_, day.Intervals = heartbeatRequest(t, client, http.MethodGet, "/api/v1/users/current/durations"+query+"&slice_by=project&timezone=UTC", key, "", http.StatusOK)
	var durations struct {
		Data []struct {
			Seconds float64 `json:"duration"`
		} `json:"data"`
		GrandTotal *models.SummariesGrandTotal `json:"grand_total"`
	}
	require.NoError(t, json.Unmarshal(day.Intervals, &durations))
	require.NotNil(t, durations.GrandTotal, "duration API must return a total for %s", day.Date)
	day.IntervalCount = len(durations.Data)
	day.DurationTotalSeconds = durations.GrandTotal.TotalSeconds
	for _, interval := range durations.Data {
		day.SerializedIntervalTotal += interval.Seconds
	}
	day.SerializedIntervalTotal = activitySeconds(day.SerializedIntervalTotal)
	day.Summary, day.SummaryTotalSeconds = readActivitySummary(t, client, key, day.Date, day.Date)
}

func readActivitySummary(t *testing.T, client *http.Client, key, from, through string) (json.RawMessage, float64) {
	t.Helper()
	end, err := time.Parse(time.DateOnly, through)
	require.NoError(t, err)
	query := url.Values{"from": {from + "T00:00:00Z"}, "to": {end.AddDate(0, 0, 1).Format(time.RFC3339)}}
	_, body := heartbeatRequest(t, client, http.MethodGet, "/api/v1/summary?"+query.Encode(), key, "", http.StatusOK)
	var summary models.Summary
	require.NoError(t, json.Unmarshal(body, &summary))
	require.NotEmpty(t, summary.UserID, "summary API must return a summary for %s to %s", from, through)
	total := summary.TotalTime().Seconds()
	summary.UserID = ""
	for _, items := range summary.MappedItems() {
		// Keep ranking by seconds while making equal totals deterministic.
		sort.Slice(*items, func(i, j int) bool {
			a, b := (*items)[i], (*items)[j]
			if a.Total != b.Total {
				return a.Total > b.Total
			}
			return a.Key < b.Key
		})
	}
	return json.RawMessage(authJSON(t, summary)), total
}

func activityPeriods(t *testing.T, client *http.Client, key string, days []activityBaselineDay, selected string) []activityBaselinePeriod {
	t.Helper()
	for i := len(days) - 1; selected == "" && i >= 0; i-- {
		if days[i].SummaryTotalSeconds >= (2 * time.Hour).Seconds() {
			selected = days[i].Date
			break
		}
	}
	require.NotEmpty(t, selected, "the capture must contain a day with at least two hours in the current summary")
	day, err := time.Parse(time.DateOnly, selected)
	require.NoError(t, err)
	daysSinceMonday := (int(day.Weekday()) + 6) % 7
	week := day.AddDate(0, 0, -daysSinceMonday)
	month := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
	periods := []activityBaselinePeriod{
		{Name: "day", From: selected, Through: selected},
		{Name: "week", From: week.Format(time.DateOnly), Through: week.AddDate(0, 0, 6).Format(time.DateOnly)},
		{Name: "month", From: month.Format(time.DateOnly), Through: month.AddDate(0, 1, -1).Format(time.DateOnly)},
	}
	for i := range periods {
		period := &periods[i]
		for _, day := range days {
			if day.Date >= period.From && day.Date <= period.Through {
				period.Stored += day.Stored
				period.IntervalCount += day.IntervalCount
				period.DailyDurationTotal += day.DurationTotalSeconds
				period.SerializedIntervalTotal += day.SerializedIntervalTotal
				period.DailySummaryTotal += day.SummaryTotalSeconds
			}
		}
		period.SerializedIntervalTotal = activitySeconds(period.SerializedIntervalTotal)
		if period.Name == "day" {
			for _, day := range days {
				if day.Date == selected {
					period.Summary = day.Summary
					period.SummaryTotalSeconds = day.SummaryTotalSeconds
					break
				}
			}
		} else {
			period.Summary, period.SummaryTotalSeconds = readActivitySummary(t, client, key, period.From, period.Through)
		}
	}
	return periods
}

func activitySeconds(seconds float64) float64 {
	return math.Round(seconds*1e6) / 1e6
}
