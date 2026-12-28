//go:build e2e

package e2e

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"testing"
	"time"

	"github.com/muety/wakapi/models"
	v1 "github.com/muety/wakapi/models/compat/wakatime/v1"
	"github.com/muety/wakapi/services"
	"github.com/stretchr/testify/require"
)

func TestOrganizationSummary(t *testing.T) {
	smtp, inbox := startSMTPCapture(t)
	client, db, _ := startAPI(t, smtp, "FRONTEND_URI=https://app.example.test")
	ownerID, owner := seedUser(t, db, "summary-owner@example.test")
	memberID, member := seedUser(t, db, "summary-member@example.test")
	outsiderID, outsider := seedUser(t, db, "summary-outsider@example.test")

	const item = "/api/v1/organizations/acme"
	heartbeatRequest(t, client, http.MethodPost, "/api/v1/organizations", owner, `{"name":"Acme"}`, 201)
	_, err := db.Exec(context.Background(), "UPDATE users SET location='UTC' WHERE id IN ($1, $2)", ownerID, memberID)
	require.NoError(t, err)

	_, err = db.Exec(context.Background(), "UPDATE users SET name = 'Organization Owner' WHERE id = $1", ownerID)
	require.NoError(t, err)
	_, err = db.Exec(context.Background(), "UPDATE users SET name = ' ', username = 'summary-member' WHERE id = $1", memberID)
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

	// The owner's activity is available exclusively through a stored summary.
	var storedID int64
	require.NoError(t, db.QueryRow(context.Background(), `INSERT INTO summaries (user_id, from_time, to_time, num_heartbeats)
		VALUES ($1, $2, $3, 1) RETURNING id`, ownerID, day, next).Scan(&storedID))
	_, err = db.Exec(context.Background(), `INSERT INTO summary_items (summary_id, type, key, total)
		VALUES ($1, $2, 'stored', 45), ($1, $3, 'coding', 45)`, storedID, models.SummaryProject, models.SummaryCategory)
	require.NoError(t, err)

	shared := read(owner)
	require.Len(t, shared.Contributors, 2)
	contributorNames := make(map[string]string)
	contributorLines := make(map[string]services.LineChanges)
	for _, contributor := range shared.Contributors {
		contributorNames[contributor.ID] = contributor.Name
		contributorLines[contributor.ID] = contributor.LineChanges
	}
	require.Equal(t, map[string]string{ownerID: "Organization Owner", memberID: "summary-member@example.test"}, contributorNames)
	require.Equal(t, map[string]services.LineChanges{
		ownerID:  {},
		memberID: {AIAdditions: 3, AIDeletions: 1, HumanAdditions: 2},
	}, contributorLines)
	require.ElementsMatch(t, []services.OrganizationActivity{
		{Date: day.Format(time.DateOnly), MemberID: ownerID, Projects: map[string]float64{"stored": 45}, Categories: map[string]float64{"coding": 45}, Seconds: 45},
		{Date: day.Format(time.DateOnly), MemberID: memberID, Projects: map[string]float64{"work": 60}, Categories: map[string]float64{"ai coding": 60}, Seconds: 60},
		{Date: next.Format(time.DateOnly), MemberID: memberID, Projects: map[string]float64{"work": 60}, Categories: map[string]float64{"ai coding": 60}, Seconds: 60},
	}, shared.Activity)
	require.Equal(t, float64(120), shared.ActiveSeconds)
	require.Equal(t, int64(3), shared.AIAdditions)
	require.Equal(t, int64(2), shared.HumanAdditions)
	require.Equal(t, map[string]services.LineChanges{
		day.Format(time.DateOnly):  {AIAdditions: 3, HumanAdditions: 2},
		next.Format(time.DateOnly): {AIDeletions: 1},
	}, shared.DailyLineChanges)

	personalQuery := "?timezone=UTC&start=" + day.Format(time.DateOnly) + "&end=" + next.Format(time.DateOnly)
	memberPath := item + "/members/" + memberID + "/summary" + personalQuery
	heartbeatRequest(t, client, http.MethodGet, memberPath, "", "", 401)
	heartbeatRequest(t, client, http.MethodGet, memberPath, outsider, "", 404)
	heartbeatRequest(t, client, http.MethodGet, memberPath, member, "", 403)
	heartbeatRequest(t, client, http.MethodGet, item+"/members/"+outsiderID+"/summary"+personalQuery, owner, "", 404)
	res, body := heartbeatRequest(t, client, http.MethodGet, memberPath, owner, "", 200)
	require.Equal(t, "no-store", res.Header.Get("Cache-Control"))
	var memberReport struct {
		Data struct {
			Name             string
			Start            string
			End              string
			Timezone         string
			Summaries        v1.SummariesViewModel
			DailyLineChanges map[string]services.LineChanges `json:"daily_line_changes"`
		}
	}
	require.NoError(t, json.Unmarshal(body, &memberReport))
	require.Equal(t, "summary-member@example.test", memberReport.Data.Name)
	require.Equal(t, day.Format(time.DateOnly), memberReport.Data.Start)
	require.Equal(t, next.Format(time.DateOnly), memberReport.Data.End)
	require.Equal(t, "UTC", memberReport.Data.Timezone)
	require.Len(t, memberReport.Data.Summaries.Data, 2)
	require.Equal(t, day.Format(time.DateOnly), memberReport.Data.Summaries.Data[0].Range.Date)
	require.Equal(t, next.Format(time.DateOnly), memberReport.Data.Summaries.Data[1].Range.Date)
	require.Equal(t, shared.DailyLineChanges, memberReport.Data.DailyLineChanges)

	var personalSeconds, personalActiveSeconds float64
	var personalAIAdditions, personalHumanAdditions int64
	for _, key := range []string{owner, member} {
		_, body := heartbeatRequest(t, client, http.MethodGet, "/api/v1/users/current/summaries"+personalQuery, key, "", 200)
		var personal v1.SummariesViewModel
		require.NoError(t, json.Unmarshal(body, &personal))
		if key == member {
			require.Equal(t, personal, memberReport.Data.Summaries)
		}
		personalSeconds += personal.CumulativeTotal.Seconds
		personalActiveSeconds += personal.CumulativeTotal.Seconds * (personal.WritePercentage / 100)
		personalAIAdditions += personal.LineAdditions.AIAdditions
		personalHumanAdditions += personal.LineAdditions.HumanAdditions
	}
	var orgSeconds float64
	for _, row := range shared.Activity {
		orgSeconds += row.Seconds
	}
	require.Equal(t, personalSeconds, orgSeconds)
	require.Equal(t, personalActiveSeconds, shared.ActiveSeconds)
	require.Equal(t, personalAIAdditions, shared.AIAdditions)
	require.Equal(t, personalHumanAdditions, shared.HumanAdditions)

	memberSummary := read(member)
	require.Len(t, memberSummary.Contributors, 2)
	require.Contains(t, memberSummary.Contributors, services.OrganizationContributor{
		ID: memberID, Name: "You", LineChanges: contributorLines[memberID],
	})
	for i, contributor := range shared.Contributors {
		require.Equal(t, contributor.ID, memberSummary.Contributors[i].ID)
	}
	require.Equal(t, shared.Activity, memberSummary.Activity)

	durationQuery := "?date=" + day.Format(time.DateOnly)
	memberDurations := item + "/members/" + memberID + "/durations"
	heartbeatRequest(t, client, http.MethodGet, memberDurations+durationQuery, "", "", 401)
	heartbeatRequest(t, client, http.MethodGet, memberDurations+durationQuery, outsider, "", 404)
	heartbeatRequest(t, client, http.MethodGet, memberDurations+durationQuery, member, "", 403)
	heartbeatRequest(t, client, http.MethodGet, item+"/members/"+outsiderID+"/durations"+durationQuery, owner, "", 404)
	for _, slice := range []string{"", "&slice_by=focus"} {
		res, scoped := heartbeatRequest(t, client, http.MethodGet, memberDurations+durationQuery+slice, owner, "", 200)
		require.Equal(t, "no-store", res.Header.Get("Cache-Control"))
		_, personal := heartbeatRequest(t, client, http.MethodGet, "/api/v1/users/current/durations"+durationQuery+slice, member, "", 200)
		require.JSONEq(t, string(personal), string(scoped))
	}

	_, err = db.Exec(context.Background(), "UPDATE users SET location=$1 WHERE id=$2", "Asia/Tokyo", memberID)
	require.NoError(t, err)
	_, scoped := heartbeatRequest(t, client, http.MethodGet, memberDurations+"?date="+next.Format(time.DateOnly)+"&timezone=UTC", owner, "", 200)
	var memberDay struct {
		Start    time.Time
		Timezone string
	}
	require.NoError(t, json.Unmarshal(scoped, &memberDay))
	require.Equal(t, "Asia/Tokyo", memberDay.Timezone)
	require.True(t, memberDay.Start.Equal(next.Add(-9*time.Hour)))

	_, shiftedReport := heartbeatRequest(t, client, http.MethodGet, memberPath, owner, "", 200)
	require.NoError(t, json.Unmarshal(shiftedReport, &memberReport))
	require.Equal(t, "Asia/Tokyo", memberReport.Data.Timezone)
	require.Equal(t, day.Format(time.DateOnly), memberReport.Data.Summaries.Data[0].Range.Date)
	require.True(t, memberReport.Data.Summaries.Data[0].Range.Start.Equal(day.Add(-9*time.Hour)))

	shifted := read(member)
	require.ElementsMatch(t, []services.OrganizationActivity{
		{Date: day.Format(time.DateOnly), MemberID: ownerID, Projects: map[string]float64{"stored": 45}, Categories: map[string]float64{"coding": 45}, Seconds: 45},
		{Date: next.Format(time.DateOnly), MemberID: memberID, Projects: map[string]float64{"work": 120}, Categories: map[string]float64{"ai coding": 120}, Seconds: 120},
	}, shifted.Activity)
	require.Equal(t, map[string]services.LineChanges{
		next.Format(time.DateOnly): {AIAdditions: 3, HumanAdditions: 2, AIDeletions: 1},
	}, shifted.DailyLineChanges)
}
