//go:build e2e

package e2e

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

func TestOrganizationCRUD(t *testing.T) {
	client, db, _ := startAPI(t, nil)
	ownerID, owner := registerHeartbeatUser(t, client, "owner@example.test")
	otherID, other := registerHeartbeatUser(t, client, "other@example.test")
	const path = "/api/v1/organizations"
	const item = path + "/acme"
	const create = `{"name":"Acme","slug":"Acme","description":"Team"}`
	const update = `{"name":"Acme Labs"}`
	call := func(method, url, key, body string, status int) string {
		t.Helper()
		_, raw := heartbeatRequest(t, client, method, url, key, body, status)
		if status == 204 {
			require.Empty(t, raw)
			return ""
		}
		if status >= 400 {
			return ""
		}
		var response struct{ Data json.RawMessage }
		require.NoError(t, json.Unmarshal(raw, &response))
		return string(response.Data)
	}
	call("GET", path, "", "", 401)
	require.JSONEq(t, "[]", call("GET", path, owner, "", 200))
	call("POST", path, owner, `{"name":"   ","slug":"bad"}`, 400)
	call("POST", path, owner, `{"name":"Test","slug":"a/b"}`, 400)
	created := call("POST", path, owner, create, 201)
	var org map[string]string
	require.NoError(t, json.Unmarshal([]byte(created), &org))
	require.NotEmpty(t, org["id"])
	var creator string
	require.NoError(t, db.QueryRow(context.Background(), "SELECT created_by FROM organizations WHERE id=$1", org["id"]).Scan(&creator))
	require.Equal(t, ownerID, creator)
	t.Run("creator is required", func(t *testing.T) {
		_, err := db.Exec(context.Background(), "UPDATE organizations SET created_by=NULL WHERE id=$1", org["id"])
		var violation *pgconn.PgError
		require.ErrorAs(t, err, &violation)
		require.Equal(t, "23502", violation.Code)
	})
	require.Equal(t, map[string]string{"id": org["id"], "slug": "acme", "name": "Acme", "description": "Team", "timezone": "UTC", "role": "owner"}, org)
	call("POST", path, other, `{"name":"Duplicate","slug":"acme"}`, 409)
	require.JSONEq(t, created, call("GET", item, owner, "", 200))
	require.JSONEq(t, "["+created+"]", call("GET", path, owner, "", 200))
	require.JSONEq(t, "[]", call("GET", path, other, "", 200))
	call("GET", item, other, "", 404)
	call("PUT", item, other, update, 404)
	call("DELETE", item, other, "", 404)
	_, err := db.Exec(context.Background(), "INSERT INTO organization_members (organization_id,user_id,role) VALUES ($1,$2,'member')", org["id"], otherID)
	require.NoError(t, err)
	org["role"] = "member"
	require.JSONEq(t, authJSON(t, org), call("GET", item, other, "", 200))
	call("PUT", item, other, update, 403)
	call("DELETE", item, other, "", 403)
	call("PUT", item, owner, `{"name":"Change","slug":"new"}`, 400)
	org["role"] = "owner"
	org["name"] = "Acme Labs"
	org["description"] = ""
	require.JSONEq(t, authJSON(t, org), call("PUT", item, owner, update, 200))
	require.JSONEq(t, authJSON(t, org), call("GET", item, owner, "", 200))
	call("DELETE", item, owner, "", 204)
	call("GET", item, owner, "", 404)
	require.JSONEq(t, "[]", call("GET", path, other, "", 200))
	var count int
	require.NoError(t, db.QueryRow(context.Background(), "SELECT count(*) FROM organization_members").Scan(&count))
	require.Zero(t, count)
	call("POST", path, other, create, 201)

	t.Run("owner failure rolls back creation", func(t *testing.T) {
		ctx := context.Background()
		_, err := db.Exec(ctx, "ALTER TABLE organization_members ADD CONSTRAINT reject_owner CHECK (role <> 'owner') NOT VALID")
		require.NoError(t, err)
		defer func() {
			_, err := db.Exec(ctx, "ALTER TABLE organization_members DROP CONSTRAINT reject_owner")
			require.NoError(t, err)
		}()
		call("POST", path, owner, `{"name":"Fail","slug":"fail"}`, 500)
		var count int
		require.NoError(t, db.QueryRow(ctx, "SELECT count(*) FROM organizations WHERE slug='fail'").Scan(&count))
		require.Zero(t, count)
	})

	t.Run("concurrent claims have one winner", func(t *testing.T) {
		results := make(chan int, 2)
		for _, key := range []string{owner, other} {
			req := newHeartbeatRequest(t, "POST", path, key, `{"name":"Race","slug":"race"}`)
			go func(req *http.Request) {
				res, err := client.Do(req)
				if err != nil {
					t.Error(err)
					results <- 0
					return
				}
				res.Body.Close()
				results <- res.StatusCode
			}(req)
		}
		require.ElementsMatch(t, []int{201, 409}, []int{<-results, <-results})
	})
}
