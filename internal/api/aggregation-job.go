package api

import (
	"context"
	"time"

	datastructure "github.com/duke-git/lancet/v2/datastructure/set"
	"github.com/riverqueue/river"
)

type AggregationArgs struct{}

func (AggregationArgs) Kind() string { return "aggregation" }

type RegenerateSummaryArgs struct {
	UserID string `json:"user_id"`
}

func (RegenerateSummaryArgs) Kind() string { return "regenerate_summaries" }

func (a *APIv1) aggregationWorker(ctx context.Context, _ *river.Job[AggregationArgs]) error {
	return a.services.Aggregation().AggregateSummaries(ctx, datastructure.New[string]())
}

func (a *APIv1) regenerateSummaryWorker(ctx context.Context, job *river.Job[RegenerateSummaryArgs]) error {
	userID := job.Args.UserID
	if err := a.services.Summary().DeleteByUser(userID); err != nil {
		return err
	}
	return a.services.Aggregation().AggregateSummaries(ctx, datastructure.New(userID))
}

// The daily run and manual regeneration both write the same summary rows.
func serializeAggregation[T river.JobArgs](a *APIv1, work func(context.Context, *river.Job[T]) error) func(context.Context, *river.Job[T]) error {
	const summaryLockID int64 = 0x57414b414e410001
	return func(ctx context.Context, job *river.Job[T]) error {
		tx, err := a.river.Driver().GetExecutor().Begin(ctx)
		if err != nil {
			return err
		}
		defer func() {
			releaseCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = tx.Rollback(releaseCtx)
		}()

		if _, err := tx.PGAdvisoryXactLock(ctx, summaryLockID); err != nil {
			return err
		}
		return work(ctx, job)
	}
}
