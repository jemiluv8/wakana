package api

import (
	"context"
	"log/slog"
	"time"

	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/internal/jobs"
	"github.com/riverqueue/river"
)

type CountTotalTimeArgs struct{}

func (CountTotalTimeArgs) Kind() string { return "count_total_time" }

type ComputeOldestHeartbeatsArgs struct{}

func (ComputeOldestHeartbeatsArgs) Kind() string { return "compute_oldest_heartbeats" }

func (a *APIv1) countTotalTimeWorker(ctx context.Context, _ *river.Job[CountTotalTimeArgs]) error {
	return a.services.Misc().CountTotalTime(ctx)
}

func (a *APIv1) computeOldestHeartbeatsWorker(ctx context.Context, _ *river.Job[ComputeOldestHeartbeatsArgs]) error {
	return a.services.Misc().ComputeOldestHeartbeats(ctx)
}

func (a *APIv1) miscPeriodicJobs() []*river.PeriodicJob {
	makeJob := func(interval time.Duration, args river.JobArgs, marker string) *river.PeriodicJob {
		rows, err := a.services.KeyValue().GetByPrefix(marker)
		if err != nil {
			slog.Warn("could not check initial maintenance job status", "kind", args.Kind(), "error", err)
		}
		return river.NewPeriodicJob(river.PeriodicInterval(interval), func() (river.JobArgs, *river.InsertOpts) {
			return args, jobs.UniqueActive(false)
		}, &river.PeriodicJobOpts{RunOnStart: len(rows) == 0})
	}

	periodic := []*river.PeriodicJob{
		makeJob(time.Hour, CountTotalTimeArgs{}, config.KeyLatestTotalTime),
		makeJob(6*time.Hour, ComputeOldestHeartbeatsArgs{}, config.KeyFirstHeartbeat),
	}
	return periodic
}
