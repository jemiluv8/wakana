package api

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	datastructure "github.com/duke-git/lancet/v2/datastructure/set"
	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/models"
	"github.com/muety/wakapi/services"
	"github.com/riverqueue/river"
	"github.com/stretchr/testify/require"
)

type reportWorkerService struct {
	services.IReportService
	send func() error
}

func (s reportWorkerService) SendWeeklyReports() error { return s.send() }

type leaderboardWorkerService struct {
	services.ILeaderboardService
	generate func() error
}

func (s leaderboardWorkerService) GenerateWeeklyLeaderboards() error { return s.generate() }

type aggregationWorkerService func(datastructure.Set[string]) error

func (s aggregationWorkerService) AggregateSummaries(_ context.Context, users datastructure.Set[string]) error {
	return s(users)
}

type housekeepingWorkerService struct {
	cleanInactive func(time.Time) error
}

func (s housekeepingWorkerService) CleanInactiveUsers(cutoff time.Time) error {
	return s.cleanInactive(cutoff)
}

func TestRiverWorkersDelegation(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
	}{
		{name: "success"},
		{name: "service failure", err: errors.New("service failed")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := map[string]int{}
			api := &APIv1{services: &services.ServicesMock{
				ReportFunc: func() services.IReportService {
					return reportWorkerService{send: func() error {
						calls["reports"]++
						return tc.err
					}}
				},
				LeaderBoardFunc: func() services.ILeaderboardService {
					return leaderboardWorkerService{generate: func() error {
						calls["leaderboard"]++
						return tc.err
					}}
				},
				AggregationFunc: func() services.IAggregationService {
					return aggregationWorkerService(func(users datastructure.Set[string]) error {
						calls["aggregation"]++
						require.NotNil(t, users)
						require.True(t, users.IsEmpty(), "the scheduled job aggregates all users")
						return tc.err
					})
				},
			}}
			ctx := context.Background()
			require.ErrorIs(t, api.weeklyReportWorker(ctx, &river.Job[WeeklyReportArgs]{}), tc.err)
			require.ErrorIs(t, api.leaderboardWorker(ctx, &river.Job[LeaderboardArgs]{}), tc.err)
			require.ErrorIs(t, api.aggregationWorker(ctx, &river.Job[AggregationArgs]{}), tc.err)
			require.Equal(t, map[string]int{"reports": 1, "leaderboard": 1, "aggregation": 1}, calls)
		})
	}
}

func TestRiverInactiveUsersWorker(t *testing.T) {
	cfg := config.Empty()
	api := &APIv1{config: cfg}
	ctx := context.Background()
	job := &river.Job[HousekeepingInactiveUsersArgs]{}

	for _, disabled := range []int{0, -1} {
		cfg.App.MaxInactiveMonths = disabled
		require.NoError(t, api.housekeepingInactiveUsersWorker(ctx, job))
	}

	cfg.App.MaxInactiveMonths = 6
	for _, cleanupErr := range []error{nil, errors.New("cleanup failed")} {
		calls := 0
		api.services = &services.ServicesMock{
			HouseKeepingFunc: func() services.IHousekeepingService {
				return housekeepingWorkerService{cleanInactive: func(cutoff time.Time) error {
					calls++
					require.WithinDuration(t, time.Now().AddDate(0, -6, 0), cutoff, time.Second)
					return cleanupErr
				}}
			},
		}
		require.ErrorIs(t, api.housekeepingInactiveUsersWorker(ctx, job), cleanupErr)
		require.Equal(t, 1, calls)
	}
}

func TestRiverJobKinds(t *testing.T) {
	for want, args := range map[string]river.JobArgs{
		"weekly_reports":              WeeklyReportArgs{},
		"leaderboard_generation":      LeaderboardArgs{},
		"aggregation":                 AggregationArgs{},
		"regenerate_summaries":        RegenerateSummaryArgs{},
		"count_total_time":            CountTotalTimeArgs{},
		"compute_oldest_heartbeats":   ComputeOldestHeartbeatsArgs{},
		"wakatime_import":             WakatimeImportArgs{},
		"housekeeping_inactive_users": HousekeepingInactiveUsersArgs{},
		"refresh_insights":            RefreshInsightsArgs{},
	} {
		require.Equal(t, want, args.Kind())
	}
}

type importWorkerTransport func(*http.Request) (*http.Response, error)

func (f importWorkerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type importWorkerUser struct {
	services.IUserService
	user *models.User
}

func (s importWorkerUser) GetUserById(string) (*models.User, error) { return s.user, nil }

type importWorkerHeartbeats struct {
	services.IHeartbeatService
	insert func([]*models.Heartbeat) error
}

func (s importWorkerHeartbeats) InsertBatch(batch []*models.Heartbeat) error {
	return s.insert(batch)
}

func TestRiverWakatimeImportPersistsHeartbeats(t *testing.T) {
	previousConfig := config.Get()
	config.Set(config.Empty())
	t.Cleanup(func() { config.Set(previousConfig) })
	previousTransport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previousTransport })
	http.DefaultTransport = importWorkerTransport(func(req *http.Request) (*http.Response, error) {
		var body string
		switch req.URL.Path {
		case config.WakatimeApiAllTimeUrl:
			body = `{"data":{"range":{"start_date":"2024-10-02","end_date":"2024-10-02"}}}`
		case config.WakatimeApiHeartbeatsUrl:
			body = `{"data":[{"time":1727863200,"entity":"inside.go","type":"file","human_line_changes":4}]}`
		default:
			body = `{"data":[],"total_pages":1}`
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	user := &models.User{ID: "fixture-user", WakatimeApiUrl: "https://fixture.example", WakatimeApiKey: "fixture"}
	var saved []*models.Heartbeat
	api := &APIv1{services: &services.ServicesMock{
		UsersFunc: func() services.IUserService { return importWorkerUser{user: user} },
		HeartbeatFunc: func() services.IHeartbeatService {
			return importWorkerHeartbeats{insert: func(items []*models.Heartbeat) error {
				saved = append(saved, items...)
				return nil
			}}
		},
	}}
	start := time.Unix(1727863200, 0)
	job := &river.Job[WakatimeImportArgs]{
		Args: WakatimeImportArgs{UserID: user.ID, From: start, To: start.Add(time.Minute), ForceLegacy: true},
	}
	require.NoError(t, api.wakatimeImportWorker(context.Background(), job))
	require.Len(t, saved, 1)
	require.Equal(t, user.ID, saved[0].UserID)
	require.Equal(t, "inside.go", saved[0].Entity)
	require.NotNil(t, saved[0].HumanLineChanges)
	require.EqualValues(t, 4, *saved[0].HumanLineChanges)
	require.Nil(t, saved[0].AILineChanges)
}
