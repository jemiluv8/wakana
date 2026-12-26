//go:build e2e

package e2e

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/muety/wakapi/models"
	compat "github.com/muety/wakapi/models/compat/wakatime/v1"
	"github.com/stretchr/testify/require"
)

func TestAttributedDurations(t *testing.T) {
	client, db, _ := startAPI(t, nil, "WAKAPI_HEARTBEAT_MAX_AGE=876000h")
	userID, key := registerHeartbeatUser(t, client, "attributed-durations@example.test")
	day := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, -1)
	events := []struct {
		offset                            time.Duration
		project, entity, language, branch string
		write                             bool
	}{
		{-30*time.Second + 500*time.Millisecond, "other", "other.go", "Go", "main", true},
		{30*time.Second + 500*time.Millisecond, "repo", "code", "Go", "main", true},
		{150*time.Second + 500*time.Millisecond, "repo", "code", "Python", "feature", false},
		{270*time.Second + 500*time.Millisecond, "repo", "code", "Python", "main", true},
		{570*time.Second + 500*time.Millisecond, "repo", "code", "Python", "main", true},
	}
	payloads := make([]map[string]any, 0, len(events))
	for _, event := range events {
		stamp := day.Add(event.offset)
		payloads = append(payloads, map[string]any{
			"time": float64(stamp.UnixMilli()) / 1000, "type": "file", "entity": event.entity,
			"project": event.project, "language": event.language, "branch": event.branch, "is_write": event.write,
		})
	}
	_, response := heartbeatRequest(t, client, http.MethodPost, bulkHeartbeatPath, key, authJSON(t, payloads), http.StatusCreated)
	requireHeartbeatResponses(t, response, len(events))

	const path = "/api/compat/wakatime/v1/users/current/durations?timezone=UTC&date="
	type row struct {
		Project  string  `json:"project"`
		Language string  `json:"language"`
		Time     float64 `json:"time"`
		Seconds  float64 `json:"duration"`
	}
	read := func(t *testing.T, date time.Time, query string) []row {
		t.Helper()
		_, response := heartbeatRequest(t, client, http.MethodGet, path+date.Format(time.DateOnly)+query, key, "", http.StatusOK)
		var result struct {
			Data     []row     `json:"data"`
			Start    time.Time `json:"start"`
			End      time.Time `json:"end"`
			Timezone string    `json:"timezone"`
		}
		require.NoError(t, json.Unmarshal(response, &result))
		require.Equal(t, "UTC", result.Timezone)
		require.Equal(t, date, result.Start)
		require.Equal(t, date.AddDate(0, 0, 1), result.End)
		return result.Data
	}
	start := float64(day.Unix())
	require.Equal(t, []row{{"other", "", start, 30.5}, {"repo", "", start + 30.5, 240}}, read(t, day, "&timeout=5"))
	require.Equal(t, []row{{"other", "", start - 29.5, 29.5}}, read(t, day.AddDate(0, 0, -1), ""))
	require.Equal(t, []row{{"repo", "Go", start + 30.5, 120}, {"repo", "Python", start + 150.5, 120}}, read(t, day, "&project=repo&slice_by=language"))
	require.Equal(t, []row{{"repo", "", start + 30.5, 120}}, read(t, day, "&project=repo&branches=main,release"))
	require.Equal(t, []row{{"repo", "", start + 30.5, 240}}, read(t, day, "&timeout=5&project=repo&writes_only=true"))

	summaryPath := "/api/v1/summary?timeout=5&project=repo&from=" +
		day.Format(time.DateOnly) + "&to=" + day.AddDate(0, 0, 1).Format(time.DateOnly)
	_, response = heartbeatRequest(t, client, http.MethodGet, summaryPath, key, "", http.StatusOK)
	var summary models.Summary
	require.NoError(t, json.Unmarshal(response, &summary))
	require.Equal(t, 4*time.Minute, summary.TotalTime())
	require.Equal(t, 2*time.Minute, summary.TotalTimeByKey(models.SummaryLanguage, "Go"))
	require.Equal(t, 2*time.Minute, summary.TotalTimeByKey(models.SummaryLanguage, "Python"))

	t.Run("project summaries only include the selected project", func(t *testing.T) {
		const route = "/api/v1/users/current/summaries"
		date := day.Format(time.DateOnly)
		query := url.Values{"start": {date}, "end": {date}, "timezone": {"UTC"}, "project": {"repo"}}
		_, body := heartbeatRequest(t, client, http.MethodGet, route+"?"+query.Encode(), key, "", http.StatusOK)
		var result compat.SummariesViewModel
		require.NoError(t, json.Unmarshal(body, &result))
		require.Len(t, result.Data, 1)
		require.Len(t, result.Data[0].Projects, 1)
		require.Equal(t, "repo", result.Data[0].Projects[0].Name)
		require.Equal(t, 240.0, result.Data[0].GrandTotal.TotalSeconds)
		require.Len(t, result.Data[0].Entities, 1)
		require.Equal(t, "code", result.Data[0].Entities[0].Name)
		require.Len(t, result.Data[0].Branches, 2)

		query.Set("project", "project-without-activity")
		_, body = heartbeatRequest(t, client, http.MethodGet, route+"?"+query.Encode(), key, "", http.StatusOK)
		var empty compat.SummariesViewModel
		require.NoError(t, json.Unmarshal(body, &empty))
		require.Len(t, empty.Data, 1)
		require.Zero(t, empty.Data[0].GrandTotal.TotalSeconds)
		require.Empty(t, empty.Data[0].Projects)
		require.Empty(t, empty.Data[0].Entities)
		require.Empty(t, empty.Data[0].Branches)
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var legacyID int64
	require.NoError(t, db.QueryRow(ctx, `INSERT INTO summaries (user_id, from_time, to_time, num_heartbeats)
		VALUES ($1, $2, $3, 1) RETURNING id`, userID, day, day.AddDate(0, 0, 1)).Scan(&legacyID))
	_, err := db.Exec(ctx, `INSERT INTO summary_items (summary_id, type, key, total) VALUES ($1, $2, 'legacy', 9999)`, legacyID, models.SummaryProject)
	require.NoError(t, err)
	_, err = db.Exec(ctx, `UPDATE key_string_values SET value = $1 WHERE key = $2`, strconv.FormatInt(legacyID, 10), models.SummaryCutoverKey)
	require.NoError(t, err)

	defaultSummaryPath := "/api/v1/summary?from=" + day.Format(time.DateOnly) + "&to=" + day.AddDate(0, 0, 1).Format(time.DateOnly)
	_, response = heartbeatRequest(t, client, http.MethodGet, defaultSummaryPath, key, "", http.StatusOK)
	var defaultSummary models.Summary
	require.NoError(t, json.Unmarshal(response, &defaultSummary))
	require.Equal(t, 270*time.Second, defaultSummary.TotalTime())

	const nativeRoute = "/api/v1/users/current/durations"
	const compatRoute = "/api/compat/wakatime/v1/users/current/durations"
	dateQuery := "?date=" + day.Format(time.DateOnly) + "&timezone=UTC"

	t.Run("native response includes entity metadata and a grand total", func(t *testing.T) {
		_, body := heartbeatRequest(t, client, http.MethodGet, nativeRoute+dateQuery, key, "", http.StatusOK)
		// The focus dashboard requests the native endpoint without a timezone override.
		focusQuery := "?date=" + day.Format(time.DateOnly) + "&slice_by=focus"
		_, focusBody := heartbeatRequest(t, client, http.MethodGet, nativeRoute+focusQuery, key, "", http.StatusOK)
		require.JSONEq(t, string(body), string(focusBody))
		var result struct {
			Data []struct {
				Project  string  `json:"project"`
				Entity   string  `json:"entity"`
				Language string  `json:"language"`
				Branch   string  `json:"branch"`
				Category string  `json:"category"`
				Time     float64 `json:"time"`
				Duration float64 `json:"duration"`
			} `json:"data"`
			GrandTotal *models.SummariesGrandTotal `json:"grand_total"`
		}
		require.NoError(t, json.Unmarshal(body, &result))
		require.Len(t, result.Data, 3)
		require.Equal(t, "other", result.Data[0].Project)
		require.Equal(t, 30.5, result.Data[0].Duration)
		require.Equal(t, "code", result.Data[1].Entity)
		require.Equal(t, "Go", result.Data[1].Language)
		require.Equal(t, "main", result.Data[1].Branch)
		require.Equal(t, "coding", result.Data[1].Category)
		require.Equal(t, start+30.5, result.Data[1].Time)
		require.Equal(t, 120.0, result.Data[1].Duration)
		require.Equal(t, "Python", result.Data[2].Language)
		require.Equal(t, "feature", result.Data[2].Branch)
		require.Equal(t, 120.0, result.Data[2].Duration)
		require.NotNil(t, result.GrandTotal)
		require.Equal(t, 271.0, result.GrandTotal.TotalSeconds)
	})

	t.Run("compatibility projections", func(t *testing.T) {
		for _, tc := range []struct{ slice, field, value string }{
			{"PROJECT", "", ""},
			{"os", "operating_system", "Unknown"},
			{"editor", "editor", "Unknown"},
			{"category", "category", "coding"},
			{"machine", "machine", heartbeatMachine},
		} {
			t.Run(tc.slice, func(t *testing.T) {
				path := compatRoute + dateQuery + "&project=repo&branches=,,&slice_by=" + tc.slice
				_, body := heartbeatRequest(t, client, http.MethodGet, path, key, "", http.StatusOK)
				var result struct {
					Data       []map[string]any `json:"data"`
					GrandTotal json.RawMessage  `json:"grand_total"`
				}
				require.NoError(t, json.Unmarshal(body, &result))
				require.Nil(t, result.GrandTotal)
				require.Len(t, result.Data, 1)
				row := result.Data[0]
				require.Equal(t, "repo", row["project"])
				require.Equal(t, 240.0, row["duration"])
				require.NotContains(t, row, "entity")
				require.NotContains(t, row, "language")
				if tc.field != "" {
					require.Equal(t, tc.value, row[tc.field])
				}
			})
		}
	})

	t.Run("timeout controls gaps", func(t *testing.T) {
		short := read(t, day, "&timeout=1")
		require.NotNil(t, short)
		require.Empty(t, short)
		require.Equal(t, []row{{"other", "", start, 30.5}, {"repo", "", start + 30.5, 540}}, read(t, day, "&timeout=6"))
	})

	t.Run("local calendar days across daylight saving changes", func(t *testing.T) {
		for _, tc := range []struct{ date, start, end string }{
			{"2025-03-09", "2025-03-09T08:00:00Z", "2025-03-10T07:00:00Z"},
			{"2025-11-02", "2025-11-02T07:00:00Z", "2025-11-03T08:00:00Z"},
		} {
			t.Run(tc.date, func(t *testing.T) {
				query := url.Values{"date": {tc.date}, "timezone": {"America/Los_Angeles"}}
				_, body := heartbeatRequest(t, client, http.MethodGet, compatRoute+"?"+query.Encode(), key, "", http.StatusOK)
				var result struct {
					Data     []row  `json:"data"`
					Start    string `json:"start"`
					End      string `json:"end"`
					Timezone string `json:"timezone"`
				}
				require.NoError(t, json.Unmarshal(body, &result))
				require.NotNil(t, result.Data)
				require.Empty(t, result.Data)
				require.Equal(t, tc.start, result.Start)
				require.Equal(t, tc.end, result.End)
				require.Equal(t, "America/Los_Angeles", result.Timezone)
			})
		}
	})

	t.Run("validation", func(t *testing.T) {
		for _, tc := range []struct{ name, query, message string }{
			{"required date", "", "invalid date"},
			{"impossible date", "?date=2025-02-29", "invalid date"},
			{"unknown timezone", dateQuery + "x", "invalid timezone"},
			{"unsupported slice", dateQuery + "&slice_by=dependencies", "unsupported slice_by value"},
			{"zero timeout", dateQuery + "&timeout=0", "timeout must be a positive integer in minutes"},
			{"fractional timeout", dateQuery + "&timeout=2.5", "timeout must be a positive integer in minutes"},
			{"overflowing timeout", dateQuery + "&timeout=9223372036854775807", "timeout must be a positive integer in minutes"},
			{"invalid writes flag", dateQuery + "&writes_only=maybe", "writes_only must be a boolean"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				_, body := heartbeatRequest(t, client, http.MethodGet, nativeRoute+tc.query, key, "", http.StatusBadRequest)
				require.JSONEq(t, authJSON(t, map[string]string{"error": tc.message}), string(body))
			})
		}
	})

	t.Run("authentication and account ownership", func(t *testing.T) {
		_, otherKey := registerHeartbeatUser(t, client, "duration-other-account@example.test")
		ownerRoute := strings.Replace(nativeRoute, "/current/", "/"+userID+"/", 1)
		heartbeatRequest(t, client, http.MethodGet, nativeRoute+dateQuery, "", "", http.StatusUnauthorized)
		heartbeatRequest(t, client, http.MethodGet, ownerRoute+dateQuery, otherKey, "", http.StatusUnauthorized)
		_, explicit := heartbeatRequest(t, client, http.MethodGet, ownerRoute+dateQuery, key, "", http.StatusOK)
		_, current := heartbeatRequest(t, client, http.MethodGet, nativeRoute+dateQuery, key, "", http.StatusOK)
		require.JSONEq(t, string(current), string(explicit))
	})

	t.Run("database failure", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, err := db.Exec(ctx, `ALTER TABLE heartbeats RENAME TO duration_test_unavailable`)
		require.NoError(t, err)
		for _, route := range []string{nativeRoute, compatRoute} {
			_, body := heartbeatRequest(t, client, http.MethodGet, route+dateQuery, key, "", http.StatusInternalServerError)
			require.JSONEq(t, `{"error":"error computing durations"}`, string(body))
		}
	})
}
