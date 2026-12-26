package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/muety/wakapi/mocks"
	"github.com/muety/wakapi/models"
	"github.com/muety/wakapi/services"
	"github.com/patrickmn/go-cache"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestPublicProfileSharing(t *testing.T) {
	user := models.User{
		ID: "demo", Email: "private@example.test", Location: "UTC",
		ShareDataMaxDays: 1, ShareLanguages: true,
	}
	db, err := gorm.Open(postgres.Open("host=localhost"), &gorm.Config{DisableAutomaticPing: true})
	require.NoError(t, err)
	require.NoError(t, db.Callback().Query().Replace("gorm:query", func(tx *gorm.DB) {
		*tx.Statement.Dest.(*models.User) = user
		tx.RowsAffected = 1
	}))

	summary := new(mocks.SummaryServiceMock)
	summary.On("Generate", mock.Anything, mock.Anything).Return(&models.Summary{
		Languages: models.SummaryItems{{Key: "Go", Total: 3600}},
		Projects:  models.SummaryItems{{Key: "private-project", Total: 3600}},
		Categories: models.SummaryItems{
			{Key: "coding", Total: 1800},
			{Key: "ai_coding", Total: 600},
			{Key: "meeting", Total: 1200},
		},
	}, nil).Once()

	now := time.Date(2026, time.December, 26, 12, 0, 0, 0, time.UTC)
	api := &APIv1{
		db: db,
		services: &services.ServicesMock{
			SummaryFunc: func() services.ISummaryService { return summary },
		},
		cache: cache.New(time.Hour, 0),
		overrideTime: func() time.Time {
			return now
		},
	}
	router := chi.NewRouter()
	router.Get("/profiles/{user}", api.GetPublicProfile)
	getProfile := func() *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/profiles/demo", nil))
		return recorder
	}

	requestStarted := time.Now()
	recorder := getProfile()
	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, "no-store", recorder.Header().Get("Cache-Control"))
	require.NotContains(t, recorder.Body.String(), "private@example.test")
	require.NotContains(t, recorder.Body.String(), "private-project")

	var profile struct {
		Activity publicProfileActivity `json:"activity"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &profile))
	require.Equal(t, []publicActivityDay{{Date: "2026-12-26", Seconds: 3600}}, profile.Activity.Days)
	require.Equal(t, []publicActivityItem{{Name: "Go", Seconds: 3600}}, profile.Activity.Breakdowns["languages"])
	require.Len(t, profile.Activity.Breakdowns["categories"], 3)
	require.NotNil(t, profile.Activity.AICodingPercentage)
	require.Equal(t, 25.0, *profile.Activity.AICodingPercentage)

	cached := api.cache.Items()
	require.Len(t, cached, 1)
	for _, item := range cached {
		expiresAt := time.Unix(0, item.Expiration)
		require.False(t, expiresAt.Before(requestStarted.Add(24*time.Hour)))
		require.False(t, expiresAt.After(time.Now().Add(24*time.Hour)))
	}

	now = now.Add(13 * time.Hour)
	require.JSONEq(t, recorder.Body.String(), getProfile().Body.String())

	user.ShareLanguages = false
	require.NotContains(t, getProfile().Body.String(), `"languages"`)

	user.ShareDataMaxDays = 0
	require.Equal(t, http.StatusNotFound, getProfile().Code)
	summary.AssertExpectations(t)
}
