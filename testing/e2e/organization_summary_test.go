//go:build e2e

package e2e

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"testing"
	"time"

	"github.com/muety/wakapi/services"
	"github.com/stretchr/testify/require"
)

func TestOrganizationSummary(t *testing.T) {
	smtp, inbox := startSMTPCapture(t)
	client, db, _ := startAPI(t, smtp, "FRONTEND_URI=https://app.example.test")
	ownerID, owner := registerHeartbeatUser(t, client, "summary-owner@example.test")
	memberID, member := registerHeartbeatUser(t, client, "summary-member@example.test")
	_, outsider := registerHeartbeatUser(t, client, "summary-outsider@example.test")

	const item = "/api/v1/organizations/acme"
	heartbeatRequest(t, client, http.MethodPost, "/api/v1/organizations", owner, `{"name":"Acme"}`, 201)
	_, err := db.Exec(context.Background(), "UPDATE users SET location='UTC' WHERE id IN ($1, $2)", ownerID, memberID)
	require.NoError(t, err)

	day := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, -1)
	next := day.AddDate(0, 0, 1)
	query := item + "/summary?start=" + day.Format(time.DateOnly) + "&end=" + next.Format(time.DateOnly)
	heartbeatRequest(t, client, http.MethodGet, query, "", "", 401)
	heartbeatRequest(t, client, http.MethodGet, query, outsider, "", 404)
	heartbeatRequest(t, client, http.MethodGet, item+"/summary?start=2026-04-02&end=2026-04-01", owner, "", 400)

	payload := []map[string]any{
		{"time": next.Add(-time.Minute).Unix(), "entity": "main.go", "type": "file", "project": "work", "category": "ai coding", "is_write": true, "ai_line_changes": 3, "human_line_changes": 2},
		{"time": next.Add(time.Minute).Unix(), "entity": "main.go", "type": "file", "project": "work", "category": "ai coding", "is_write": true, "ai_line_changes": -1},
	}
	_, rows := heartbeatRequest(t, client, http.MethodPost, bulkHeartbeatPath, member, authJSON(t, payload), 201)
	requireHeartbeatResponses(t, rows, len(payload))

	read := func(key string) services.OrganizationSummary {
		t.Helper()
		res, raw := heartbeatRequest(t, client, http.MethodGet, query, key, "", 200)
		require.Equal(t, "no-store", res.Header.Get("Cache-Control"))
		var response struct{ Data services.OrganizationSummary }
		require.NoError(t, json.Unmarshal(raw, &response))
		return response.Data
	}
	heartbeatRequest(t, client, http.MethodPost, item+"/invitations", owner, `{"email":"summary-member@example.test"}`, 201)
	heartbeatRequest(t, client, http.MethodGet, query, member, "", 404)
	require.Empty(t, read(owner).Activity)
	select {
	case message := <-inbox:
		matches := regexp.MustCompile(`/invitations/acme\?token=([a-f0-9]{64})"`).FindStringSubmatch(message.data)
		require.Len(t, matches, 2)
		heartbeatRequest(t, client, http.MethodPost, item+"/invitations/accept", member, authJSON(t, map[string]string{"token": matches[1]}), 200)
	default:
		t.Fatal("missing invitation email")
	}

	shared := read(owner)
	require.Len(t, shared.Contributors, 2)
	require.Equal(t, []services.OrganizationActivity{
		{Date: day.Format(time.DateOnly), MemberID: memberID, Project: "work", Category: "ai coding", Seconds: 60},
		{Date: next.Format(time.DateOnly), MemberID: memberID, Project: "work", Category: "ai coding", Seconds: 60},
	}, shared.Activity)
	require.Equal(t, float64(120), shared.ActiveSeconds)
	require.Equal(t, int64(3), shared.AIAdditions)
	require.Equal(t, int64(2), shared.HumanAdditions)

	memberSummary := read(member)
	require.Len(t, memberSummary.Contributors, 2)
	for i, contributor := range shared.Contributors {
		require.Equal(t, contributor.ID, memberSummary.Contributors[i].ID)
	}
	require.Equal(t, shared.Activity, memberSummary.Activity)
	require.Equal(t, "UTC", shared.Organization.Timezone)

	const timezone = item + "/timezone"
	heartbeatRequest(t, client, http.MethodPut, timezone, owner, `{"timezone":"Invalid/Zone"}`, 400)
	heartbeatRequest(t, client, http.MethodPut, timezone, member, `{"timezone":"Asia/Tokyo"}`, 403)
	heartbeatRequest(t, client, http.MethodPut, timezone, owner, `{"timezone":"Asia/Tokyo"}`, 204)
	shifted := read(member)
	require.Equal(t, "Asia/Tokyo", shifted.Organization.Timezone)
	require.Equal(t, []services.OrganizationActivity{
		{Date: next.Format(time.DateOnly), MemberID: memberID, Project: "work", Category: "ai coding", Seconds: 120},
	}, shifted.Activity)
}
