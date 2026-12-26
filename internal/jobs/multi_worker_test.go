package jobs

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/muety/wakapi/config"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/require"
)

type queueFixtureArgs struct {
	UserID string `json:"user_id"`
}

func (queueFixtureArgs) Kind() string { return "queue_fixture" }

type periodicFixtureArgs struct{}

func (periodicFixtureArgs) Kind() string { return "periodic_fixture" }

func TestRiverCoordinatesTwoWorkers(t *testing.T) {
	dsn := os.Getenv("WAKANA_RIVER_TEST_DSN")
	if dsn == "" {
		t.Skip("set WAKANA_RIVER_TEST_DSN to a PostgreSQL URL")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	admin, err := pgxpool.New(ctx, dsn)
	require.NoError(t, err)
	defer admin.Close()

	schema := fmt.Sprintf("river_test_%d", time.Now().UnixNano())
	_, err = admin.Exec(ctx, "CREATE SCHEMA "+schema)
	require.NoError(t, err)
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, err := admin.Exec(cleanup, "DROP SCHEMA "+schema+" CASCADE")
		require.NoError(t, err)
	}()

	scopedURL, err := url.Parse(dsn)
	require.NoError(t, err)
	options := scopedURL.Query()
	options.Set("search_path", schema)
	scopedURL.RawQuery = options.Encode()
	cfg := config.Empty()
	cfg.Db.DSN = scopedURL.String()
	require.NoError(t, RiverMigrate(cfg))

	var workCalls, periodicCalls atomic.Int32
	release := make(chan struct{})

	newWorkerSet := func() *river.Workers {
		workers := river.NewWorkers()
		river.AddWorker(workers, river.WorkFunc(func(ctx context.Context, job *river.Job[queueFixtureArgs]) error {
			workCalls.Add(1)
			select {
			case <-release:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}))
		river.AddWorker(workers, river.WorkFunc(func(context.Context, *river.Job[periodicFixtureArgs]) error {
			periodicCalls.Add(1)
			return nil
		}))
		return workers
	}

	first, err := NewRiverClient(ctx, newWorkerSet(), cfg)
	require.NoError(t, err)
	second, err := NewRiverClient(ctx, newWorkerSet(), cfg)
	require.NoError(t, err)

	for _, client := range []*river.Client[pgx.Tx]{first, second} {
		client.PeriodicJobs().Add(river.NewPeriodicJob(river.PeriodicInterval(time.Hour), func() (river.JobArgs, *river.InsertOpts) {
			return periodicFixtureArgs{}, UniqueActive(false)
		}, &river.PeriodicJobOpts{RunOnStart: true}))
		require.NoError(t, client.Start(ctx))
		defer func() {
			cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			require.NoError(t, client.Stop(cleanup))
		}()
	}

	args := queueFixtureArgs{UserID: "same-user"}
	var insertErrs [2]error
	var jobIDs [2]int64
	var requests sync.WaitGroup
	for i, insert := range []func(context.Context, river.JobArgs, *river.InsertOpts) (*rivertype.JobInsertResult, error){first.Insert, second.Insert} {
		requests.Add(1)
		go func() {
			defer requests.Done()
			result, err := insert(ctx, args, UniqueActive(true))
			insertErrs[i] = err
			if err == nil {
				jobIDs[i] = result.Job.ID
			}
		}()
	}
	requests.Wait()
	require.NoError(t, insertErrs[0])
	require.NoError(t, insertErrs[1])
	require.Equal(t, jobIDs[0], jobIDs[1])
	require.Eventually(t, func() bool { return workCalls.Load() == 1 }, 10*time.Second, 25*time.Millisecond)

	whileRunning, err := second.Insert(ctx, args, UniqueActive(true))
	require.NoError(t, err)
	require.True(t, whileRunning.UniqueSkippedAsDuplicate)

	close(release)
	require.Eventually(t, func() bool {
		job, err := second.JobGet(ctx, jobIDs[0])
		return err == nil && job.State == rivertype.JobStateCompleted
	}, 10*time.Second, 25*time.Millisecond)

	nextRun, err := second.Insert(ctx, args, UniqueActive(true))
	require.NoError(t, err)
	require.NotEqual(t, jobIDs[0], nextRun.Job.ID)
	require.Eventually(t, func() bool {
		return workCalls.Load() == 2 && periodicCalls.Load() == 1
	}, 10*time.Second, 25*time.Millisecond)

	scheduled, err := first.JobList(ctx, river.NewJobListParams().Kinds("periodic_fixture"))
	require.NoError(t, err)
	require.Len(t, scheduled.Jobs, 1)
}
