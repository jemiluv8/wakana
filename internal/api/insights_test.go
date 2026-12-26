package api

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/mocks"
	"github.com/muety/wakapi/models"
	"github.com/muety/wakapi/services"
	"github.com/riverqueue/river"
	"github.com/stretchr/testify/require"
)

func TestNextInsightsRefresh(t *testing.T) {
	sunday := time.Date(2026, time.December, 27, 0, 0, 0, 0, time.UTC)
	require.Equal(t, sunday, nextInsightsRefresh(sunday.Add(-time.Second)))
	require.Equal(t, sunday.AddDate(0, 0, 7), nextInsightsRefresh(sunday))
	require.Equal(t, sunday.AddDate(0, 0, 7), nextInsightsRefresh(sunday.In(time.FixedZone("UTC-8", -8*60*60))))
}

func TestRefreshInsightsWorkerReusesCurrentSnapshots(t *testing.T) {
	users := []*models.User{{ID: "first", Location: "UTC"}, {ID: "second", Location: "UTC"}}
	now := time.Date(2026, time.December, 26, 12, 0, 0, 0, time.UTC)
	userService := new(mocks.UserServiceMock)
	userService.On("GetAll").Return(users, nil).Once()
	kv := new(mocks.KeyValueServiceMock)
	for _, user := range users {
		key := config.KeyInsightsPrefix + user.ID
		value, err := json.Marshal(insightsSnapshot{Timezone: user.Location, ExpiresAt: nextInsightsRefresh(now)})
		require.NoError(t, err)
		kv.On("GetString", key).Return(&models.KeyStringValue{Key: key, Value: string(value)}, nil).Once()
	}
	api := &APIv1{
		services: &services.ServicesMock{
			UsersFunc:    func() services.IUserService { return userService },
			KeyValueFunc: func() services.IKeyValueService { return kv },
		},
		overrideTime: func() time.Time { return now },
	}

	require.NoError(t, api.refreshInsightsWorker(context.Background(), &river.Job[RefreshInsightsArgs]{}))
	userService.AssertExpectations(t)
	kv.AssertExpectations(t)
}
