package services

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/models"
	summarytypes "github.com/muety/wakapi/types"
	"gorm.io/gorm"
)

type MiscService struct {
	userService      IUserService
	heartbeatService IHeartbeatService
	summaryService   ISummaryService
	keyValueService  IKeyValueService
}

func NewMiscService(db *gorm.DB) *MiscService {
	summaryService := NewSummaryService(db)
	userService := NewUserService(db)
	heartbeatService := NewHeartbeatService(db)
	keyValueService := NewKeyValueService(db)

	return &MiscService{
		userService:      userService,
		heartbeatService: heartbeatService,
		summaryService:   summaryService,
		keyValueService:  keyValueService,
	}
}

func (srv *MiscService) CountTotalTime(ctx context.Context) error {
	users, err := srv.userService.GetAll()
	if err != nil {
		return fmt.Errorf("fetch users for time counting: %w", err)
	}

	var total time.Duration
	for _, user := range users {
		if err := ctx.Err(); err != nil {
			return err
		}
		request := summarytypes.NewSummaryRequest(time.Time{}, time.Now(), &models.User{ID: user.ID})
		result, err := srv.summaryService.Generate(request, summarytypes.DefaultProcessingOptions())
		if err != nil {
			return fmt.Errorf("count total time for user %s: %w", user.ID, err)
		}
		total += result.TotalTime()
	}

	return errors.Join(
		srv.keyValueService.PutString(&models.KeyStringValue{Key: config.KeyLatestTotalTime, Value: total.String()}),
		srv.keyValueService.PutString(&models.KeyStringValue{Key: config.KeyLatestTotalUsers, Value: strconv.Itoa(len(users))}),
	)
}

func (srv *MiscService) ComputeOldestHeartbeats(ctx context.Context) error {
	results, err := srv.heartbeatService.GetFirstByUsers()
	if err != nil {
		return err
	}

	var saveErr error
	for _, entry := range results {
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.Time.T().IsZero() {
			continue
		}
		saveErr = errors.Join(saveErr, srv.keyValueService.PutString(&models.KeyStringValue{
			Key:   fmt.Sprintf("%s_%s", config.KeyFirstHeartbeat, entry.User),
			Value: entry.Time.T().Format(time.RFC822Z),
		}))
	}
	return saveErr
}
