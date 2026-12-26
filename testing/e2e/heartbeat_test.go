//go:build e2e

package e2e

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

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
	client, db, _ := startAPI(t, nil, "TZ=Europe/Amsterdam")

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
