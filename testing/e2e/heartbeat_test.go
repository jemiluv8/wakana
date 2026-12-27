//go:build e2e

package e2e

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/muety/wakapi/config"
	compat "github.com/muety/wakapi/models/compat/wakatime/v1"
	"github.com/stretchr/testify/require"
)

const (
	singleHeartbeatPath = "/api/heartbeat"
	bulkHeartbeatPath   = "/api/compat/wakatime/v1/users/current/heartbeats.bulk"
	readHeartbeatPath   = "/api/compat/wakatime/v1/users/current/heartbeats"
	heartbeatMachine    = "e2e-workstation"
)

type heartbeatInput map[string]json.RawMessage

func TestHeartbeatAPI(t *testing.T) {
	day := time.Now().UTC().Truncate(24 * time.Hour).Add(-24 * time.Hour)
	batches, origin := loadHeartbeatCapture(t, day)
	// Exercise the server’s UTC policy on a host configured for another zone.
	client, db, _ := startAPI(t, nil, "TZ=Europe/Amsterdam", "WAKAPI_DB_MAX_CONNECTIONS=1")

	t.Run("replay captured batches", func(t *testing.T) {
		id, key := registerHeartbeatUser(t, client, "heartbeat-replay@example.test")
		expected := make(map[string][]compat.HeartbeatEntry)
		for _, batch := range batches {
			replay := make([]heartbeatInput, 0, len(batch))
			for _, payload := range batch {
				var input struct {
					compat.HeartbeatEntry
					UserAgent string `json:"user_agent"`
				}
				require.NoError(t, json.Unmarshal([]byte(authJSON(t, payload)), &input))
				entry := input.HeartbeatEntry
				seconds, err := entry.Time.Float64()
				require.NoError(t, err)
				stamp := origin.Add(time.Duration(seconds * float64(time.Second))).Round(time.Millisecond)
				replay = append(replay, heartbeatAt(payload, stamp))
				entry.Time = json.Number(strconv.FormatInt(stamp.Unix(), 10))
				entry.UserId = id
				entry.UserAgentId = input.UserAgent
				entry.MachineNameId = heartbeatMachine

				// The initial file batch seeds project-1. App placeholders in the
				// following requests inherit that project and its branch.
				switch entry.Type {
				case "app":
					entry.Project = "project-1"
					entry.Branch = "branch-1"
				case "domain":
					entry.Branch, entry.Language = "", ""
				}
				if entry.Category == "" {
					entry.Category = "coding"
				}
				day := stamp.Format(time.DateOnly)
				expected[day] = append(expected[day], entry)
			}
			_, body := heartbeatRequest(t, client, http.MethodPost, bulkHeartbeatPath, key, authJSON(t, replay), http.StatusCreated)
			requireHeartbeatResponses(t, body, len(batch))
		}

		total := 0
		for day, want := range expected {
			entries := readHeartbeats(t, client, key, day)
			for i := range entries {
				require.NotEmpty(t, entries[i].Id)
				require.False(t, entries[i].CreatedAt.IsZero())
				entries[i].Id = ""
				entries[i].CreatedAt = time.Time{}
			}
			require.ElementsMatch(t, want, entries, "readback for %s", day)
			total += len(entries)
		}
		require.Equal(t, 22, total)
	})

	t.Run("raw AI metadata round trips", func(t *testing.T) {
		_, key := registerHeartbeatUser(t, client, "heartbeat-ai-metadata@example.test")
		stamp := day.Add(12 * time.Hour)
		recorded := map[string]any{
			"time": stamp.Unix(), "type": "file", "entity": "ai.go",
			"ai_session": "session-example", "ai_subscription_plan": "plan-example",
			"ai_input_tokens": int64(12000), "ai_cached_input_tokens": int64(0),
			"ai_output_tokens": int64(670), "ai_prompt_length": int64(4200),
		}
		heartbeatRequest(t, client, http.MethodPost, singleHeartbeatPath, key, authJSON(t, recorded), http.StatusCreated)
		retry := map[string]any{
			"time": stamp.Unix(), "type": "file", "entity": "ai.go", "ai_input_tokens": 1,
		}
		omitted := map[string]any{
			"time": stamp.Add(time.Minute).Unix(), "type": "file", "entity": "ai.go", "ai_input_tokens": nil,
		}
		heartbeatRequest(t, client, http.MethodPost, bulkHeartbeatPath, key,
			authJSON(t, []map[string]any{retry, omitted}), http.StatusCreated)

		query := url.Values{"date": {stamp.Format(time.DateOnly)}}
		_, body := heartbeatRequest(t, client, http.MethodGet, readHeartbeatPath+"?"+query.Encode(), key, "", http.StatusOK)
		var response struct {
			Data []heartbeatInput `json:"data"`
		}
		require.NoError(t, json.Unmarshal(body, &response))
		require.Len(t, response.Data, 2)
		for field, value := range recorded {
			if strings.HasPrefix(field, "ai_") {
				require.JSONEq(t, authJSON(t, value), string(response.Data[0][field]), field)
				require.NotContains(t, response.Data[1], field)
			}
		}
	})

	t.Run("insights aggregate recorded line changes", func(t *testing.T) {
		id, key := registerHeartbeatUser(t, client, "heartbeat-insights@example.test")
		heartbeatRequest(t, client, http.MethodGet, "/api/v1/insights", "", "", http.StatusUnauthorized)

		stamp := day.Add(12 * time.Hour)
		// The captured count predates AI attribution and contributes only to human deletions.
		recorded := heartbeatAt(batches[0][1], stamp)
		var recordedHumanChanges int
		require.NoError(t, json.Unmarshal(recorded["human_line_changes"], &recordedHumanChanges))
		require.Negative(t, recordedHumanChanges)
		heartbeatRequest(t, client, http.MethodPost, singleHeartbeatPath, key, authJSON(t, recorded), http.StatusCreated)

		mixed := heartbeatAt(recorded, stamp.Add(time.Minute))
		mixed["human_line_changes"] = json.RawMessage("3")
		mixed["ai_line_changes"] = json.RawMessage("-1")
		mixed["category"] = json.RawMessage(`"ai coding"`)
		uncounted := heartbeatAt(recorded, stamp.Add(2*time.Minute))
		delete(uncounted, "human_line_changes")
		duplicate := heartbeatAt(uncounted, stamp.Add(2*time.Minute))
		duplicate["ai_line_changes"] = json.RawMessage("5")
		batch := authJSON(t, []heartbeatInput{recorded, mixed, uncounted, duplicate})
		for range 2 {
			heartbeatRequest(t, client, http.MethodPost, bulkHeartbeatPath, key, batch, http.StatusCreated)
		}
		heartbeatRequest(t, client, http.MethodPost, singleHeartbeatPath, key, authJSON(t, duplicate), http.StatusCreated)
		entries := readHeartbeats(t, client, key, stamp.Format(time.DateOnly))
		require.Len(t, entries, 3)
		var withoutCounts *compat.HeartbeatEntry
		for i := range entries {
			if entries[i].Time.String() == strconv.FormatInt(stamp.Add(2*time.Minute).Unix(), 10) {
				withoutCounts = &entries[i]
				break
			}
		}
		require.NotNil(t, withoutCounts)
		require.Nil(t, withoutCounts.HumanLineChanges)
		require.Nil(t, withoutCounts.AILineChanges)

		insightsClient := &http.Client{Transport: client.Transport, Timeout: 25 * time.Second}
		httpResponse, response := heartbeatRequest(t, insightsClient, http.MethodGet, "/api/v1/insights", key, "", http.StatusOK)
		require.Equal(t, "no-store", httpResponse.Header.Get("Cache-Control"))
		var insights struct {
			Days []struct {
				Date string `json:"date"`
			} `json:"days"`
			AIShare          float64                   `json:"ai_coding_percentage"`
			DailyLineChanges map[string]map[string]int `json:"daily_line_changes"`
		}
		require.NoError(t, json.Unmarshal(response, &insights))
		require.Len(t, insights.Days, 365)
		require.Positive(t, insights.AIShare)
		require.Equal(t, map[string]map[string]int{
			stamp.Format(time.DateOnly): {
				"ai_additions": 0, "ai_deletions": 1, "human_additions": 3, "human_deletions": -recordedHumanChanges,
			},
		}, insights.DailyLineChanges)

		t.Run("dashboard reads daily line changes separately", func(t *testing.T) {
			const route = "/api/v1/insights/line-changes"
			date := stamp.Format(time.DateOnly)
			query := url.Values{"start": {date}, "end": {date}, "timezone": {"UTC"}}
			heartbeatRequest(t, client, http.MethodGet, route+"?"+query.Encode(), "", "", http.StatusUnauthorized)
			heartbeatRequest(t, client, http.MethodGet, route, key, "", http.StatusBadRequest)
			load := func() map[string]map[string]int {
				t.Helper()
				response, body := heartbeatRequest(t, client, http.MethodGet, route+"?"+query.Encode(), key, "", http.StatusOK)
				require.Equal(t, "no-store", response.Header.Get("Cache-Control"))
				var result map[string]map[string]int
				require.NoError(t, json.Unmarshal(body, &result))
				return result
			}

			require.Equal(t, insights.DailyLineChanges, load())
			emptyDate := stamp.AddDate(0, 0, -1).Format(time.DateOnly)
			query.Set("start", emptyDate)
			query.Set("end", emptyDate)
			require.Equal(t, map[string]map[string]int{}, load())

			// UTC noon belongs to the next local day in Kiritimati.
			localDate := stamp.Add(14 * time.Hour).Format(time.DateOnly)
			query.Set("timezone", "Pacific/Kiritimati")
			query.Set("start", localDate)
			query.Set("end", localDate)
			require.Equal(t, map[string]map[string]int{localDate: insights.DailyLineChanges[date]}, load())
		})

		var cachedJSON string
		err := db.QueryRow(context.Background(), `SELECT value FROM key_string_values WHERE key = $1`, config.KeyInsightsPrefix+id).Scan(&cachedJSON)
		require.NoError(t, err)
		var cached struct {
			ExpiresAt time.Time       `json:"expires_at"`
			Activity  json.RawMessage `json:"activity"`
		}
		require.NoError(t, json.Unmarshal([]byte(cachedJSON), &cached))
		now := time.Now().UTC()
		require.WithinRange(t, cached.ExpiresAt, now, now.Add(7*24*time.Hour))
		require.Equal(t, time.Sunday, cached.ExpiresAt.Weekday())
		require.Equal(t, 0, cached.ExpiresAt.Hour())
		require.JSONEq(t, string(response), string(cached.Activity))
	})

	t.Run("project charts and stats isolate the selected project", func(t *testing.T) {
		_, key := registerHeartbeatUser(t, client, "project-line-changes@example.test")
		stamp := day.Add(12 * time.Hour)
		project := "other & project"
		events := []map[string]any{
			{"time": stamp.Unix(), "type": "file", "entity": "first.go", "project": "repo", "human_line_changes": -3},
			{"time": stamp.Add(time.Minute).Unix(), "type": "file", "entity": "other.go", "project": project, "ai_line_changes": 7, "is_write": true},
		}
		_, body := heartbeatRequest(t, client, http.MethodPost, bulkHeartbeatPath, key, authJSON(t, events), http.StatusCreated)
		requireHeartbeatResponses(t, body, len(events))

		date := stamp.Format(time.DateOnly)
		query := url.Values{"start": {date}, "end": {date}, "timezone": {"UTC"}}
		load := func() map[string]map[string]int {
			t.Helper()
			_, body := heartbeatRequest(t, client, http.MethodGet, "/api/v1/insights/line-changes?"+query.Encode(), key, "", http.StatusOK)
			var result map[string]map[string]int
			require.NoError(t, json.Unmarshal(body, &result))
			return result
		}
		require.Equal(t, map[string]int{
			"ai_additions": 7, "ai_deletions": 0, "human_additions": 0, "human_deletions": 3,
		}, load()[date])

		query.Set("project", project)
		require.Equal(t, map[string]int{
			"ai_additions": 7, "ai_deletions": 0, "human_additions": 0, "human_deletions": 0,
		}, load()[date])

		_, body = heartbeatRequest(t, client, http.MethodGet, "/api/v1/users/current/summaries?"+query.Encode(), key, "", http.StatusOK)
		var summary compat.SummariesViewModel
		require.NoError(t, json.Unmarshal(body, &summary))
		require.Equal(t, 100.0, summary.WritePercentage)

		query.Set("project", "project-without-activity")
		require.Equal(t, map[string]map[string]int{}, load())
	})

	t.Run("summaries line additions use normalized activity categories", func(t *testing.T) {
		id, key := registerHeartbeatUser(t, client, "summary-line-categories@example.test")
		stamp := day.Add(12 * time.Hour)
		events := []map[string]any{
			{"time": stamp.Unix(), "type": "file", "entity": "default.go", "project": "repo", "ai_line_changes": 3},
			{"time": stamp.Add(time.Minute).Unix(), "type": "file", "entity": "normalized.go", "project": "repo", "human_line_changes": 9},
			{"time": stamp.Add(2 * time.Minute).Unix(), "type": "file", "entity": "deleted.go", "project": "repo", "ai_line_changes": -8, "human_line_changes": -5},
			{"time": stamp.Add(3 * time.Minute).Unix(), "type": "file", "entity": "debug.go", "project": "repo", "category": "debugging", "ai_line_changes": 20},
			{"time": stamp.Add(4 * time.Minute).Unix(), "type": "file", "entity": "other.go", "project": "other", "human_line_changes": 50},
		}
		_, body := heartbeatRequest(t, client, http.MethodPost, bulkHeartbeatPath, key, authJSON(t, events), http.StatusCreated)
		requireHeartbeatResponses(t, body, len(events))

		// Exercise stored defaults and mixed case even if ingestion normalizes new events.
		for entity, category := range map[string]string{"default.go": "", "normalized.go": " 	CoDiNg  ", "deleted.go": ""} {
			result, err := db.Exec(context.Background(), `UPDATE heartbeats SET category = $1 WHERE user_id = $2 AND entity = $3`, category, id, entity)
			require.NoError(t, err)
			require.EqualValues(t, 1, result.RowsAffected())
		}

		date := stamp.Format(time.DateOnly)
		for _, tc := range []struct {
			category   string
			ai, human  int64
			percentage float64
		}{
			{category: "coding", ai: 3, human: 9, percentage: 25},
			{category: "debugging", ai: 20, percentage: 100},
			{category: "browsing"},
		} {
			t.Run(tc.category, func(t *testing.T) {
				query := url.Values{"start": {date}, "end": {date}, "timezone": {"UTC"}, "category": {tc.category}, "project": {"repo"}}
				_, body := heartbeatRequest(t, client, http.MethodGet, "/api/v1/users/current/summaries?"+query.Encode(), key, "", http.StatusOK)
				var summary compat.SummariesViewModel
				require.NoError(t, json.Unmarshal(body, &summary))
				require.Equal(t, tc.ai, summary.LineAdditions.AIAdditions)
				require.Equal(t, tc.human, summary.LineAdditions.HumanAdditions)
				if tc.ai+tc.human == 0 {
					require.Nil(t, summary.LineAdditions.AIPercentage)
				} else {
					require.NotNil(t, summary.LineAdditions.AIPercentage)
					require.Equal(t, tc.percentage, *summary.LineAdditions.AIPercentage)
				}
			})
		}
	})

	t.Run("millisecond precision and equivalent retries", func(t *testing.T) {
		id, key := registerHeartbeatUser(t, client, "heartbeat-precision@example.test")
		stamp := day.Add(30*time.Minute + 125*time.Millisecond)
		first := heartbeatAt(batches[0][0], stamp)
		previous := heartbeatAt(first, stamp.Add(-time.Millisecond))
		heartbeatRequest(t, client, http.MethodPost, bulkHeartbeatPath, key,
			authJSON(t, []heartbeatInput{previous, first}), http.StatusCreated)

		// Retry the second heartbeat with a quoted decimal and an offset.
		first["time"] = json.RawMessage(strconv.Quote(string(first["time"])))
		heartbeatRequest(t, client, http.MethodPost, singleHeartbeatPath, key, authJSON(t, first), http.StatusCreated)
		first["time"] = json.RawMessage(strconv.Quote(stamp.In(time.FixedZone("UTC+2", 7200)).Format(time.RFC3339Nano)))
		heartbeatRequest(t, client, http.MethodPost, singleHeartbeatPath, key, authJSON(t, first), http.StatusCreated)

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		var count int
		var earliest, latest time.Time
		err := db.QueryRow(ctx, `SELECT count(*), min(time), max(time) FROM heartbeats WHERE user_id = $1`, id).
			Scan(&count, &earliest, &latest)
		require.NoError(t, err)
		require.Equal(t, 2, count)
		require.Equal(t, stamp.Add(-time.Millisecond), earliest.UTC())
		require.Equal(t, stamp, latest.UTC())
	})

	t.Run("route aliases and duplicate retries", func(t *testing.T) {
		id, key := registerHeartbeatUser(t, client, "heartbeat-routes@example.test")
		stamp := day.Add(time.Minute)
		payload := heartbeatAt(batches[0][0], stamp)
		single := authJSON(t, payload)
		bulk := authJSON(t, []heartbeatInput{payload, payload})
		for _, route := range []struct {
			path, body string
			count      int
		}{
			{singleHeartbeatPath, single, 1},
			{"/api/heartbeats", bulk, 2},
			{"/api/users/" + id + "/heartbeats", single, 1},
			{"/api/users/current/heartbeats.bulk", bulk, 2},
			{"/api/v1/users/current/heartbeats", single, 1},
			{"/api/v1/users/current/heartbeats.bulk", bulk, 2},
			{readHeartbeatPath, single, 1},
			{bulkHeartbeatPath, bulk, 2},
		} {
			_, body := heartbeatRequest(t, client, http.MethodPost, route.path, key, route.body, http.StatusCreated)
			requireHeartbeatResponses(t, body, route.count)
		}
		entries := readHeartbeats(t, client, key, stamp.Format(time.DateOnly))
		require.Len(t, entries, 1)
		require.Equal(t, id, entries[0].UserId)
		require.Equal(t, "/workspace/project-1/file-1.go", entries[0].Entity)
	})

	t.Run("authorization and invalid requests", func(t *testing.T) {
		otherID, otherKey := registerHeartbeatUser(t, client, "heartbeat-owner@example.test")
		_, key := registerHeartbeatUser(t, client, "heartbeat-errors@example.test")
		dayParam := "?date=" + day.Format(time.DateOnly)
		valid := heartbeatAt(batches[0][0], day.Add(time.Minute))
		validBody := authJSON(t, valid)

		heartbeatRequest(t, client, http.MethodPost, singleHeartbeatPath, "", validBody, http.StatusUnauthorized)
		heartbeatRequest(t, client, http.MethodPost, singleHeartbeatPath, "invalid-key", validBody, http.StatusUnauthorized)
		otherPath := "/api/compat/wakatime/v1/users/" + otherID + "/heartbeats"
		heartbeatRequest(t, client, http.MethodPost, otherPath, key, validBody, http.StatusUnauthorized)
		heartbeatRequest(t, client, http.MethodGet, otherPath+dayParam, key, "", http.StatusUnauthorized)
		heartbeatRequest(t, client, http.MethodGet, readHeartbeatPath+dayParam, "", "", http.StatusUnauthorized)

		for _, tc := range []struct {
			name, body string
		}{
			{"empty body", ""},
			{"malformed JSON", `[{`},
			{"missing timestamp", `{"type":"file","entity":"example.go"}`},
			{"invalid timestamp", `{"type":"file","entity":"example.go","time":"invalid"}`},
			{"expired timestamp", authJSON(t, heartbeatAt(valid, day.AddDate(-1, 0, 0)))},
			{"future timestamp", authJSON(t, heartbeatAt(valid, time.Now().Add(2*time.Hour)))},
			{"mixed valid and null batch", "[" + validBody + ",null]"},
			{"mixed valid and invalid batch", "[" + validBody + ",{}]"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				heartbeatRequest(t, client, http.MethodPost, bulkHeartbeatPath, key, tc.body, http.StatusBadRequest)
			})
		}
		heartbeatRequest(t, client, http.MethodGet, readHeartbeatPath, key, "", http.StatusBadRequest)
		heartbeatRequest(t, client, http.MethodGet, readHeartbeatPath+"?date=bad-date", key, "", http.StatusBadRequest)
		require.Empty(t, readHeartbeats(t, client, key, day.Format(time.DateOnly)))
		require.Empty(t, readHeartbeats(t, client, otherKey, day.Format(time.DateOnly)))
	})

	t.Run("header metadata and item override", func(t *testing.T) {
		_, key := registerHeartbeatUser(t, client, "heartbeat-metadata@example.test")
		payload := heartbeatAt(batches[0][0], day.Add(time.Minute))
		delete(payload, "user_agent")
		// ISO 8601 is also accepted as a heartbeat timestamp.
		payload["time"] = json.RawMessage(strconv.Quote(day.Add(time.Minute).Format(time.RFC3339)))
		heartbeatRequest(t, client, http.MethodPost, singleHeartbeatPath, key, authJSON(t, payload), http.StatusCreated)

		const signalAgent = "wakatime/v1.2.3 (darwin-arm64) go1.23 signal/1.0 signal-wakatime/1.0"
		override := heartbeatAt(payload, day.Add(2*time.Minute))
		override["machine"] = json.RawMessage(`"second-workstation"`)
		override["user_agent"] = json.RawMessage(strconv.Quote(signalAgent))
		heartbeatRequest(t, client, http.MethodPost, singleHeartbeatPath, key, authJSON(t, override), http.StatusCreated)

		placeholder := heartbeatAt(batches[1][0], day.Add(3*time.Minute))
		placeholder["language"] = json.RawMessage(`"<<LAST_LANGUAGE>>"`)
		placeholder["user_agent"] = json.RawMessage(`"unknown-client"`)
		req, err := http.NewRequest(http.MethodPost, "http://wakana"+singleHeartbeatPath, strings.NewReader(authJSON(t, placeholder)))
		require.NoError(t, err)
		req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(key)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", signalAgent)
		doAuth(t, client, req, http.StatusCreated)

		entries := readHeartbeats(t, client, key, day.Format(time.DateOnly))
		require.Len(t, entries, 3)
		require.Equal(t, heartbeatMachine, entries[0].MachineNameId)
		require.Equal(t, "e2e-heartbeat-client", entries[0].UserAgentId)
		require.Equal(t, "second-workstation", entries[1].MachineNameId)
		require.Equal(t, signalAgent, entries[1].UserAgentId)
		require.Equal(t, "meeting", entries[1].Category)
		require.Equal(t, "project-1", entries[2].Project)
		require.Equal(t, "branch-1", entries[2].Branch)
		require.Equal(t, "Go", entries[2].Language)
		require.Equal(t, "unknown-client", entries[2].UserAgentId)
	})

	t.Run("CORS preflight", func(t *testing.T) {
		for _, origin := range []string{"https://wakana.io", "https://editor.example.test"} {
			req, err := http.NewRequest(http.MethodOptions, "http://wakana"+bulkHeartbeatPath, nil)
			require.NoError(t, err)
			req.Header.Set("Origin", origin)
			req.Header.Set("Access-Control-Request-Method", http.MethodPost)
			req.Header.Set("Access-Control-Request-Headers", "Authorization")
			res, _ := doAuth(t, client, req, http.StatusOK)
			if origin == "https://wakana.io" {
				require.Equal(t, origin, res.Header.Get("Access-Control-Allow-Origin"))
				require.Equal(t, http.MethodPost, res.Header.Get("Access-Control-Allow-Methods"))
				require.Equal(t, "Authorization", res.Header.Get("Access-Control-Allow-Headers"))
			} else {
				require.Empty(t, res.Header.Get("Access-Control-Allow-Origin"))
			}
		}
	})

	t.Run("database failures", func(t *testing.T) {
		const email = "heartbeat-db-errors@example.test"
		_, key := registerHeartbeatUser(t, client, email)
		payload := heartbeatAt(batches[0][0], day.Add(time.Minute))
		body := authJSON(t, payload)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		// Fail the post-insert user update for just this account.
		_, err := db.Exec(ctx, `ALTER TABLE users ADD CONSTRAINT heartbeat_test_reject_has_data
			CHECK (email <> 'heartbeat-db-errors@example.test' OR has_data IS NOT TRUE)`)
		require.NoError(t, err)
		heartbeatRequest(t, client, http.MethodPost, singleHeartbeatPath, key, body, http.StatusInternalServerError)

		// Make the heartbeat table unavailable to exercise both database error
		// responses. This is the last scenario against this disposable database.
		_, err = db.Exec(ctx, `ALTER TABLE heartbeats RENAME TO heartbeat_test_unavailable`)
		require.NoError(t, err)
		heartbeatRequest(t, client, http.MethodPost, singleHeartbeatPath, key, body, http.StatusInternalServerError)
		heartbeatRequest(t, client, http.MethodGet, readHeartbeatPath+"?date="+day.Format(time.DateOnly), key, "", http.StatusInternalServerError)
	})
}

func loadHeartbeatCapture(t *testing.T, day time.Time) ([][]heartbeatInput, time.Time) {
	t.Helper()
	file, err := os.Open("testdata/heartbeats.ndjson")
	require.NoError(t, err)
	defer file.Close()

	var batches [][]heartbeatInput
	var latest float64
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var batch []heartbeatInput
		require.NoError(t, json.Unmarshal(scanner.Bytes(), &batch))
		require.NotEmpty(t, batch)
		for _, event := range batch {
			var offset float64
			require.NoError(t, json.Unmarshal(event["time"], &offset))
			latest = max(latest, offset)
		}
		batches = append(batches, batch)
	}
	require.NoError(t, scanner.Err())
	require.Len(t, batches, 3)
	require.Len(t, batches[0], 2)
	// Keep captured event spacing. Moving the newest event to yesterday at
	// noon UTC keeps the entire fixture within the configured ingestion window.
	origin := day.Add(12*time.Hour - time.Duration(latest*float64(time.Second)))
	return batches, origin
}

func heartbeatAt(source heartbeatInput, stamp time.Time) heartbeatInput {
	payload := make(heartbeatInput, len(source))
	for key, value := range source {
		payload[key] = value
	}
	payload["time"] = json.RawMessage(strconv.FormatFloat(float64(stamp.UnixNano())/float64(time.Second), 'f', 3, 64))
	return payload
}

func registerHeartbeatUser(t *testing.T, client *http.Client, email string) (string, string) {
	t.Helper()
	_, body := postAuth(t, client, "/signup", authJSON(t, map[string]string{
		"email": email, "password": "heartbeat-test-password", "password_repeat": "heartbeat-test-password",
	}), http.StatusCreated)
	var signup authResult
	require.NoError(t, json.Unmarshal(body, &signup))
	require.NotEmpty(t, signup.Data.Token)
	require.NotEmpty(t, signup.Data.User.ID)

	req := authRequest(t, http.MethodGet, "/api-key", "")
	req.Header.Set("token", signup.Data.Token)
	_, body = doAuth(t, client, req, http.StatusAccepted)
	var result struct {
		ApiKey string `json:"apiKey"`
	}
	require.NoError(t, json.Unmarshal(body, &result))
	require.NotEmpty(t, result.ApiKey)
	return signup.Data.User.ID, result.ApiKey
}

func heartbeatRequest(t *testing.T, client *http.Client, method, path, key, body string, status int) (*http.Response, []byte) {
	t.Helper()
	return doAuth(t, client, newHeartbeatRequest(t, method, path, key, body), status)
}

func newHeartbeatRequest(t *testing.T, method, path, key, body string) *http.Request {
	t.Helper()
	req, err := http.NewRequest(method, "http://wakana"+path, strings.NewReader(body))
	require.NoError(t, err)
	if key != "" {
		req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(key)))
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "e2e-heartbeat-client")
	req.Header.Set("X-Machine-Name", heartbeatMachine)
	return req
}

func requireHeartbeatResponses(t *testing.T, body []byte, count int) {
	t.Helper()
	var result struct {
		Responses [][]json.RawMessage `json:"responses"`
	}
	require.NoError(t, json.Unmarshal(body, &result))
	require.Len(t, result.Responses, count)
	for _, response := range result.Responses {
		require.Len(t, response, 2)
		require.JSONEq(t, `{"data":null,"error":null}`, string(response[0]))
		require.JSONEq(t, `201`, string(response[1]))
	}
}

func readHeartbeats(t *testing.T, client *http.Client, key, date string) []compat.HeartbeatEntry {
	t.Helper()
	_, body := heartbeatRequest(t, client, http.MethodGet, readHeartbeatPath+"?date="+date, key, "", http.StatusOK)
	var result struct {
		Data  []compat.HeartbeatEntry `json:"data"`
		Start string                  `json:"start"`
		End   string                  `json:"end"`
	}
	require.NoError(t, json.Unmarshal(body, &result))
	require.Equal(t, date+"T00:00:00Z", result.Start)
	require.Equal(t, date+"T23:59:59Z", result.End)
	return result.Data
}

func TestHeartbeatLineChangesMigration(t *testing.T) {
	app := prepareApp(t, nil)
	app.run(t, "migrate")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db := app.connect(t)

	_, err := db.Exec(ctx, `ALTER TABLE heartbeats DROP COLUMN human_line_changes, DROP COLUMN ai_line_changes`)
	require.NoError(t, err)
	_, err = db.Exec(ctx, `INSERT INTO users (id, email) VALUES ('existing', 'existing@example.test')`)
	require.NoError(t, err)
	_, err = db.Exec(ctx, `INSERT INTO heartbeats (user_id, entity, time, hash)
		VALUES ('existing', 'existing.go', now(), 'existing-event')`)
	require.NoError(t, err)

	app.run(t, "migrate")

	var entity string
	var human, ai *int32
	require.NoError(t, db.QueryRow(ctx, `SELECT entity, human_line_changes, ai_line_changes
		FROM heartbeats WHERE hash = 'existing-event'`).Scan(&entity, &human, &ai))
	require.Equal(t, "existing.go", entity)
	require.Nil(t, human)
	require.Nil(t, ai)

	var attribution string
	require.NoError(t, db.QueryRow(ctx, `
		SELECT col_description(attrelid, attnum)
		FROM pg_attribute
		WHERE attrelid = 'heartbeats'::regclass AND attname = 'human_line_changes'
	`).Scan(&attribution))
	require.Contains(t, attribution, "before AI attribution")
}
