package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	datastructure "github.com/duke-git/lancet/v2/datastructure/set"
	"github.com/duke-git/lancet/v2/datetime"
	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/models"
	summarytypes "github.com/muety/wakapi/types"
	"gorm.io/gorm"
)

const (
	aggregateIntervalDays int = 1
)

type AggregationService struct {
	userService      IUserService
	summaryService   ISummaryService
	heartbeatService IHeartbeatService
}

func NewAggregationService(db *gorm.DB) *AggregationService {
	summaryService := NewSummaryService(db)
	userService := NewUserService(db)
	heartbeatService := NewHeartbeatService(db)
	return &AggregationService{
		userService:      userService,
		summaryService:   summaryService,
		heartbeatService: heartbeatService,
	}
}

type AggregationJob struct {
	User *models.User
	From time.Time
	To   time.Time
}

func (srv *AggregationService) AggregateSummaries(ctx context.Context, userIds datastructure.Set[string]) error {
	slog.Info("generating summaries")

	// Get a map from user ids to the time of their latest summary or nil if none exists yet
	lastUserSummaryTimes, err := srv.summaryService.GetLatestByUser()
	if err != nil {
		config.Log().Error("error occurred", "error", err)
		return err
	}

	// Get a map from user ids to the time of their earliest heartbeats or nil if none exists yet
	firstUserHeartbeatTimes, err := srv.heartbeatService.GetFirstByUsers()
	if err != nil {
		config.Log().Error("error occurred", "error", err)
		return err
	}

	// Build actual lookup table from it
	firstUserHeartbeatLookup := make(map[string]models.CustomTime)
	for _, e := range firstUserHeartbeatTimes {
		firstUserHeartbeatLookup[e.User] = e.Time
	}

	// Process users in batches to avoid memory issues
	const batchSize = 100
	userIdsList := make([]string, 0)
	lastSummary := make(map[string]models.CustomTime)

	// Collect user IDs to process
	for _, e := range lastUserSummaryTimes {
		if userIds != nil && !userIds.IsEmpty() && !userIds.Contain(e.User) {
			continue
		}
		userIdsList = append(userIdsList, e.User)
		lastSummary[e.User] = e.Time
	}

	// Process users in batches
	var aggregationErr error
	for i := 0; i < len(userIdsList); i += batchSize {
		if err := ctx.Err(); err != nil {
			return err
		}
		end := i + batchSize
		if end > len(userIdsList) {
			end = len(userIdsList)
		}

		batchIds := userIdsList[i:end]

		// Fetch user objects for this batch
		users, err := srv.userService.GetManyMapped(batchIds)
		if err != nil {
			return fmt.Errorf("fetch aggregation users: %w", err)
		}

		for userID, user := range users {
			from := lastSummary[userID]
			if !from.Valid() {
				from = firstUserHeartbeatLookup[userID]
			}
			if !from.Valid() {
				continue
			}
			if err := generateUserJobs(user, from.T(), func(job AggregationJob) error {
				if err := ctx.Err(); err != nil {
					return err
				}
				return srv.process(job)
			}); err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				aggregationErr = errors.Join(aggregationErr, fmt.Errorf("aggregate summaries for %s: %w", userID, err))
			}
		}
	}

	return aggregationErr
}

func (srv *AggregationService) process(job AggregationJob) error {
	request := summarytypes.NewSummaryRequest(job.From, job.To, job.User)
	summary, err := srv.summaryService.ComputeFromDurations(request)
	if err != nil {
		return err
	}
	summary.FromTime = models.CustomTime(job.From)
	summary.ToTime = models.CustomTime(job.To)

	return srv.summaryService.Insert(summary)
}

func generateUserJobs(user *models.User, from time.Time, run func(AggregationJob) error) error {
	userTZ := user.TZ()

	from = datetime.BeginOfDay(from.In(userTZ))

	// Aggregate complete days in the user's timezone.
	end := getStartOfTodayForUser(user)
	for from.Before(end) {
		to := time.Date(
			from.Year(),
			from.Month(),
			from.Day()+aggregateIntervalDays,
			0, 0, 0, 0,
			userTZ, // Use user's timezone
		)
		if err := run(AggregationJob{user, from, to}); err != nil {
			return err
		}
		from = to
	}
	return nil
}

// getStartOfTodayForUser returns the start of today in the user's timezone
func getStartOfTodayForUser(user *models.User) time.Time {
	now := time.Now().In(user.TZ())
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, user.TZ())
}
