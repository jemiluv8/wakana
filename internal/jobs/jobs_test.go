package jobs

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/muety/wakapi/config"
	"github.com/riverqueue/river"
	"github.com/robfig/cron/v3"
	"github.com/stretchr/testify/require"
)

func TestRiverSchedules(t *testing.T) {
	// Saturday evening in a zone with a non-UTC offset.
	start := time.Date(2026, time.December, 26, 18, 0, 0, 0, time.FixedZone("UTC-5", -5*3600))
	for _, tc := range []struct {
		name     string
		schedule cron.Schedule
		next     time.Time
	}{
		{"weekly reports", EVERY_MONDAY_MORNING, time.Date(2026, time.December, 28, 6, 0, 0, 0, time.UTC)},
		{"leaderboards", EVERY_SUNDAY_MIDNIGHT, time.Date(2026, time.December, 27, 0, 0, 0, 0, time.UTC)},
		{"aggregation", DAILY_AGGREGATION, time.Date(2026, time.December, 27, 2, 15, 0, 0, time.UTC)},
		{"housekeeping", WEEKLY_HOUSEKEEPING, time.Date(2026, time.December, 27, 6, 0, 0, 0, time.UTC)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.next, tc.schedule.Next(start).UTC())
		})
	}
}

func TestRiverPoolConfiguration(t *testing.T) {
	for option, want := range map[string]pgx.QueryExecMode{
		"simple_protocol": pgx.QueryExecModeCacheStatement,
		"cache_describe":  pgx.QueryExecModeCacheDescribe,
	} {
		t.Run(option, func(t *testing.T) {
			cfg := config.Empty()
			cfg.Db.DSN = "postgres://fixture@localhost/wakana?sslmode=disable&timezone=America%2FNew_York&default_query_exec_mode=" + option
			pool, err := newRiverPool(context.Background(), cfg)
			require.NoError(t, err)
			t.Cleanup(pool.Close)
			conn := pool.Config().ConnConfig
			require.Equal(t, "UTC", conn.RuntimeParams["timezone"])
			require.Equal(t, want, conn.DefaultQueryExecMode)
		})
	}
}

func TestRiverRejectsInvalidDatabaseConfiguration(t *testing.T) {
	cfg := config.Empty()
	cfg.Db.DSN = "postgres://%"
	pool, err := newRiverPool(context.Background(), cfg)
	require.Error(t, err)
	require.Nil(t, pool)

	client, err := NewRiverClient(context.Background(), river.NewWorkers(), cfg)
	require.Error(t, err)
	require.Nil(t, client)

	require.Error(t, RiverMigrate(cfg))
}
