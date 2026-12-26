package api

import (
	"context"
	"errors"
	"fmt"

	"github.com/riverqueue/river"
	"gorm.io/gorm"
)

type RefreshInsightsArgs struct{}

func (RefreshInsightsArgs) Kind() string { return "refresh_insights" }

func (a *APIv1) refreshInsightsWorker(ctx context.Context, _ *river.Job[RefreshInsightsArgs]) error {
	users, err := a.services.Users().GetAll()
	if err != nil {
		return fmt.Errorf("list users for Insights: %w", err)
	}

	var refreshErr error
	for _, user := range users {
		if err := ctx.Err(); err != nil {
			return errors.Join(refreshErr, err)
		}
		if _, err := a.getOrRefreshInsights(ctx, user); err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			refreshErr = errors.Join(refreshErr, fmt.Errorf("refresh Insights for user %s: %w", user.ID, err))
		}
	}
	return refreshErr
}
