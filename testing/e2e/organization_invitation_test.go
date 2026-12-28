//go:build e2e

package e2e

import (
	"context"
	"encoding/json"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInviteMissingFrontend(t *testing.T) {
	smtp, inbox := startSMTPCapture(t)
	client, db, _ := startAPI(t, smtp, "FRONTEND_URI=")
	_, owner := seedUser(t, db, "owner@example.test")
	seedUser(t, db, "member@example.test")
	const root = "/api/v1/organizations"
	heartbeatRequest(t, client, "POST", root, owner, `{"name":"Acme"}`, 201)
	heartbeatRequest(t, client, "POST", root+"/acme/invitations", owner, `{"email":"member@example.test"}`, 502)
	require.Empty(t, inbox)
	var count int
	require.NoError(t, db.QueryRow(context.Background(), "SELECT count(*) FROM organization_invitations").Scan(&count))
	require.Zero(t, count)
}

func TestOrganizationInvitation(t *testing.T) {
	smtp, inbox := startSMTPCapture(t)
	client, db, _ := startAPI(t, smtp, "FRONTEND_URI=http://app.example.test")
	const email = "member@example.test"
	_, owner := seedUser(t, db, "owner@example.test")
	memberID, member := seedUser(t, db, email)
	_, stranger := seedUser(t, db, "stranger@example.test")
	const root = "/api/v1/organizations"
	const org = root + "/acme"
	const invite = org + "/invitations"
	const accept = invite + "/accept"
	const payload = `{"email":"member@example.test"}`
	call := func(method, path, key, body string, status int) string {
		t.Helper()
		_, raw := heartbeatRequest(t, client, method, path, key, body, status)
		return string(raw)
	}
	created := call("POST", root, owner, `{"name":"Acme Labs","slug":"acme"}`, 201)
	var result struct {
		Data map[string]string `json:"data"`
	}
	require.NoError(t, json.Unmarshal([]byte(created), &result))
	call("POST", invite, stranger, payload, 404)
	call("POST", invite, owner, `{"email":"bad"}`, 400)
	require.Empty(t, inbox)
	pattern := regexp.MustCompile(`href="http://app\.example\.test/invitations/acme\?token=([a-f0-9]{64})"`)
	readToken := func(response string) string {
		t.Helper()

		select {
		case msg := <-inbox:
			require.Equal(t, email, msg.recipient)
			require.Contains(t, msg.data, "Acme Labs")
			require.NotContains(t, msg.data, "/api/v1/")
			matches := pattern.FindStringSubmatch(msg.data)
			require.Len(t, matches, 2)
			require.NotContains(t, response, matches[1])
			return authJSON(t, map[string]string{"token": matches[1]})
		default:
			t.Fatal("missing invitation email")
			return ""
		}
	}
	token := readToken(call("POST", invite, owner, payload, 201))
	adminID, admin := seedUser(t, db, "admin@example.test")
	_, err := db.Exec(context.Background(), "INSERT INTO organization_members (organization_id,user_id,role) VALUES ($1,$2,'admin')", result.Data["id"], adminID)
	require.NoError(t, err)
	list := call("GET", invite, owner, "", 200)
	require.JSONEq(t, list, call("GET", invite, admin, "", 200))
	var invitations struct{ Data []map[string]string }
	require.NoError(t, json.Unmarshal([]byte(list), &invitations))
	require.Len(t, invitations.Data, 1)
	pending := invitations.Data[0]
	require.Len(t, pending, 4)
	require.NotEmpty(t, pending["id"])
	require.NotEmpty(t, pending["expires_at"])
	require.Equal(t, email, pending["email"])
	require.Equal(t, "pending", pending["status"])
	resend := invite + "/" + pending["id"] + "/resend"
	call("POST", root, stranger, `{"name":"Other","slug":"other"}`, 201)
	call("POST", root+"/other/invitations/"+pending["id"]+"/resend", stranger, "", 404)
	call("GET", invite, stranger, "", 404)
	call("POST", resend, stranger, "", 404)
	for _, key := range []string{owner, admin} {
		previous := token
		token = readToken(call("POST", resend, key, "", 200))
		require.NotEqual(t, previous, token)
		call("POST", accept, member, previous, 404)
	}

	call("GET", org, member, "", 404)
	call("POST", invite, owner, payload, 409)
	require.Empty(t, inbox)
	call("POST", invite+"/preview", stranger, token, 404)
	require.Contains(t, call("POST", invite+"/preview", member, token, 200), "Acme Labs")
	call("POST", accept, "", token, 401)
	call("POST", accept, stranger, token, 404)
	// Force the capture server to reject a resend, then use the last delivered token.
	setAddress := func(address string) {
		t.Helper()
		_, err := db.Exec(context.Background(), "UPDATE users SET email=$1 WHERE id=$2", address, memberID)
		require.NoError(t, err)
	}
	setAddress(rejectedMailRecipient)
	call("POST", resend, admin, "", 502)
	setAddress(email)
	// Race two accepts with the same emailed token. Exactly one can consume it.
	statuses := make(chan int, 2)
	for i := 0; i < 2; i++ {
		req := newHeartbeatRequest(t, "POST", accept, member, token)
		go func() {
			res, err := client.Do(req)
			if err != nil {
				t.Error(err)
				statuses <- 0
				return
			}
			res.Body.Close()
			statuses <- res.StatusCode
		}()
	}
	require.ElementsMatch(t, []int{200, 404}, []int{<-statuses, <-statuses})
	result.Data["role"] = "member"
	require.JSONEq(t, authJSON(t, result), call("GET", org, member, "", 200))
	require.JSONEq(t, authJSON(t, map[string]any{"data": []any{result.Data}}), call("GET", root, member, "", 200))
	call("POST", accept, member, token, 404)
	call("POST", invite, member, payload, 403)
	call("GET", invite, member, "", 403)
	call("POST", resend, member, "", 403)
	call("POST", resend, admin, "", 404)
	require.JSONEq(t, `{"data":[]}`, call("GET", invite, owner, "", 200))
	call("POST", invite, owner, payload, 409)
	require.Empty(t, inbox)
	require.Contains(t, call("GET", org+"/members", owner, "", 200), email)
	call("GET", org+"/members", member, "", 403)
	var count int
	require.NoError(t, db.QueryRow(context.Background(), "SELECT count(*) FROM organization_members WHERE organization_id=$1 AND user_id=$2 AND role='member'", result.Data["id"], memberID).Scan(&count))
	require.Equal(t, 1, count)

	call("POST", invite, owner, `{"email":"stranger@example.test"}`, 201)
	require.NotEmpty(t, inbox)
	msg := <-inbox
	expired := pattern.FindStringSubmatch(msg.data)
	require.Len(t, expired, 2)
	_, err = db.Exec(context.Background(), "UPDATE organization_invitations SET expires_at=now()-interval '1 day'")
	require.NoError(t, err)
	call("POST", accept, stranger, authJSON(t, map[string]string{"token": expired[1]}), 404)
	call("GET", org, stranger, "", 404)
	require.NoError(t, json.Unmarshal([]byte(call("GET", invite, admin, "", 200)), &invitations))
	require.Len(t, invitations.Data, 1)
	require.Equal(t, "expired", invitations.Data[0]["status"])
	call("POST", invite+"/"+invitations.Data[0]["id"]+"/resend", admin, "", 200)
	require.NotEmpty(t, inbox)
	renewed := <-inbox
	require.Equal(t, "stranger@example.test", renewed.recipient)
	fresh := pattern.FindStringSubmatch(renewed.data)
	require.Len(t, fresh, 2)
	call("POST", accept, stranger, authJSON(t, map[string]string{"token": fresh[1]}), 200)
	_, decliner := seedUser(t, db, "decline@example.test")
	call("POST", invite, owner, `{"email":"decline@example.test"}`, 201)
	require.NotEmpty(t, inbox)
	declined := pattern.FindStringSubmatch((<-inbox).data)
	require.Len(t, declined, 2)
	body := authJSON(t, map[string]string{"token": declined[1]})
	call("POST", invite+"/reject", member, body, 404)
	call("POST", invite+"/reject", decliner, body, 204)
	call("POST", accept, decliner, body, 404)
	call("GET", org, decliner, "", 404)
	require.Contains(t, call("GET", invite, owner, "", 200), "declined")
	seedUser(t, db, rejectedMailRecipient)
	call("POST", invite, owner, authJSON(t, map[string]string{"email": rejectedMailRecipient}), 502)
	require.NoError(t, db.QueryRow(context.Background(), "SELECT count(*) FROM organization_invitations WHERE expires_at>now() AND declined_at IS NULL").Scan(&count))
	require.Zero(t, count)
}
