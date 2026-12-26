package services

import (
	"context"
	"testing"
	"time"

	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/models"
	summarytypes "github.com/muety/wakapi/types"
	"github.com/stretchr/testify/require"
)

type queueTestUsers struct{ IUserService }

func (queueTestUsers) GetAll() ([]*models.User, error) {
	return []*models.User{{ID: "first"}, {ID: "second"}}, nil
}

type queueTestSummaries struct{ ISummaryService }

func (queueTestSummaries) Generate(*summarytypes.SummaryRequest, *summarytypes.ProcessingOptions) (*models.Summary, error) {
	return &models.Summary{Projects: models.SummaryItems{{Total: 20}}}, nil
}

type queueTestHeartbeats struct{ IHeartbeatService }

func (queueTestHeartbeats) GetFirstByUsers() ([]*models.TimeByUser, error) {
	return []*models.TimeByUser{
		{User: "first", Time: models.CustomTime(time.Date(2024, 10, 2, 12, 0, 0, 0, time.UTC))},
		{User: "second"},
	}, nil
}

type queueTestKeyValues struct {
	IKeyValueService
	writes chan *models.KeyStringValue
}

func (s queueTestKeyValues) PutString(value *models.KeyStringValue) error {
	s.writes <- value
	return nil
}

func TestMiscQueuedStatistics(t *testing.T) {
	writes := make(chan *models.KeyStringValue, 3)
	service := &MiscService{
		userService: queueTestUsers{}, summaryService: queueTestSummaries{},
		heartbeatService: queueTestHeartbeats{}, keyValueService: queueTestKeyValues{writes: writes},
	}
	require.NoError(t, service.CountTotalTime(context.Background()))
	require.NoError(t, service.ComputeOldestHeartbeats(context.Background()))
	got := map[string]string{}
	for range 3 {
		select {
		case value := <-writes:
			got[value.Key] = value.Value
		case <-time.After(3 * time.Second):
			t.Fatal("statistics were not saved")
		}
	}
	require.Equal(t, map[string]string{
		config.KeyLatestTotalTime:           "40s",
		config.KeyLatestTotalUsers:          "2",
		config.KeyFirstHeartbeat + "_first": "02 Oct 24 12:00 +0000",
	}, got)
}

func TestAggregationUsesUserCalendarDays(t *testing.T) {
	user := &models.User{ID: "first", Location: "America/New_York"}
	start := getStartOfTodayForUser(user)
	first := start.AddDate(0, 0, -2)
	var jobs []AggregationJob
	require.NoError(t, generateUserJobs(user, first.Add(12*time.Hour), func(job AggregationJob) error {
		jobs = append(jobs, job)
		return nil
	}))
	require.Len(t, jobs, 2)
	for i, job := range jobs {
		require.Equal(t, user, job.User)
		require.True(t, first.AddDate(0, 0, i).Equal(job.From))
		require.True(t, first.AddDate(0, 0, i+1).Equal(job.To))
	}
}
