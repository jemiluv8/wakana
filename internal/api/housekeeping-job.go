package api

import (
	"context"
	"time"

	"github.com/riverqueue/river"
)

type HousekeepingInactiveUsersArgs struct{}

func (HousekeepingInactiveUsersArgs) Kind() string { return "housekeeping_inactive_users" }

func (a *APIv1) housekeepingInactiveUsersWorker(_ context.Context, _ *river.Job[HousekeepingInactiveUsersArgs]) error {
	if a.config.App.MaxInactiveMonths <= 0 {
		return nil // Skip if not configured
	}

	// Calculate cutoff date for inactive users
	cutoffDate := time.Now().AddDate(0, -a.config.App.MaxInactiveMonths, 0)
	return a.services.HouseKeeping().CleanInactiveUsers(cutoffDate)
}
