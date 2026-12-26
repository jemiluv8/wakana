package api

import (
	"context"
	"errors"
	"testing"
	"time"

	datastructure "github.com/duke-git/lancet/v2/datastructure/set"
	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/mocks"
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

func (s aggregationWorkerService) AggregateSummaries(users datastructure.Set[string]) error {
	return s(users)
}

type housekeepingWorkerService struct {
	cleanData     func(*models.User, time.Time) error
	cleanInactive func(time.Time) error
}

func (s housekeepingWorkerService) CleanUserDataBefore(user *models.User, cutoff time.Time) error {
	return s.cleanData(user, cutoff)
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

func TestRiverDataCleanupWorker(t *testing.T) {
	previous := config.Get()
	cfg := config.Empty()
	config.Set(cfg)
	t.Cleanup(func() { config.Set(previous) })

	subscribedUntil := models.CustomTime(time.Now().AddDate(0, 2, 0))
	paid := &models.User{ID: "paid", SubscribedUntil: &subscribedUntil}
	free := &models.User{ID: "free"}
	otherFree := &models.User{ID: "other-free"}
	ctx := context.Background()
	job := &river.Job[HousekeepingDataCleanupArgs]{}
	users := new(mocks.UserServiceMock)
	api := &APIv1{services: &services.ServicesMock{
		UsersFunc: func() services.IUserService { return users },
	}}

	t.Run("returns user list errors", func(t *testing.T) {
		failure := errors.New("user query failed")
		users.On("GetAll").Return([]*models.User(nil), failure).Once()
		require.ErrorIs(t, api.housekeepingDataCleanupWorker(ctx, job), failure)
	})

	t.Run("skips cleanup when there is no retention limit", func(t *testing.T) {
		users.On("GetAll").Return([]*models.User{free}, nil).Once()
		require.NoError(t, api.housekeepingDataCleanupWorker(ctx, job))
	})

	t.Run("skips subscribed users and continues after a cleanup failure", func(t *testing.T) {
		cfg.App.DataRetentionMonths = 3
		cfg.Subscriptions.Enabled = true
		users.On("GetAll").Return([]*models.User{paid, free, otherFree}, nil).Once()
		var cleaned []string
		api.services.(*services.ServicesMock).HouseKeepingFunc = func() services.IHousekeepingService {
			return housekeepingWorkerService{cleanData: func(user *models.User, cutoff time.Time) error {
				require.WithinDuration(t, time.Now().AddDate(0, -3, 0), cutoff, time.Second)
				cleaned = append(cleaned, user.ID)
				if user == free {
					return errors.New("could not clean first user")
				}
				return nil
			}}
		}
		require.NoError(t, api.housekeepingDataCleanupWorker(ctx, job))
		require.Equal(t, []string{"free", "other-free"}, cleaned)
	})
	users.AssertExpectations(t)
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
		"housekeeping_data_cleanup":   HousekeepingDataCleanupArgs{},
		"housekeeping_inactive_users": HousekeepingInactiveUsersArgs{},
	} {
		require.Equal(t, want, args.Kind())
	}
}
