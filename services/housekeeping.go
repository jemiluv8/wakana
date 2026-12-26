package services

import (
	"log/slog"
	"time"

	"github.com/muety/wakapi/config"
	"gorm.io/gorm"
)

type HousekeepingService struct {
	userSrvc IUserService
}

func NewHousekeepingService(db *gorm.DB) *HousekeepingService {
	return &HousekeepingService{userSrvc: NewUserService(db)}
}

func (s *HousekeepingService) CleanInactiveUsers(before time.Time) error {
	slog.Info("cleaning up users inactive since", "date", before)
	users, err := s.userSrvc.GetAll()
	if err != nil {
		return err
	}

	var i int
	for _, u := range users {
		if u.LastLoggedInAt.T().After(before) || u.HasData {
			continue
		}

		slog.Warn("deleting user due to inactivity and no data", "userID", u.ID)
		if err := s.userSrvc.Delete(u); err != nil {
			config.Log().Error("failed to delete user", "userID", u.ID)
		} else {
			i++
		}
	}
	slog.Info("deleted users due to inactivity", "deletedCount", i, "totalCount", len(users))

	return nil
}
