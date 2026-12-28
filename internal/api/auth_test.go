package api

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestOAuthCodeIgnoresReportingTimezone(t *testing.T) {
	var request OauthCode
	require.NoError(t, json.Unmarshal([]byte(`{"code":"example-code","timezone":"Asia/Tokyo"}`), &request))

	encoded, err := json.Marshal(request)
	require.NoError(t, err)
	require.JSONEq(t, `{"code":"example-code"}`, string(encoded))
}

func TestCreateOAuthUserLeavesReportingTimezoneUnset(t *testing.T) {
	db, err := gorm.Open(postgres.Open("host=localhost"), &gorm.Config{
		DisableAutomaticPing:   true,
		SkipDefaultTransaction: true,
		DryRun:                 true,
	})
	require.NoError(t, err)

	user, err := createOAuthUser(db, "oauth@example.test")
	require.NoError(t, err)
	require.Empty(t, user.Location)
}
