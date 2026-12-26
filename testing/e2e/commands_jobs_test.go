//go:build e2e

package e2e

import (
	"context"
	"fmt"
	"os/exec"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/helpers"
	"github.com/muety/wakapi/internal/api"
	"github.com/muety/wakapi/models"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/stretchr/testify/require"
)

const commandTestUser = "command-user"
const commandTestEmail = "command-user@example.test"

func TestCLIAndRiverJobs(t *testing.T) {
	smtpAddr, inbox := startSMTPCapture(t)
	app := prepareApp(t, smtpAddr,
		"WAKAPI_MAX_INACTIVE_MONTHS=2",
	)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	db := app.connect(t)

	for _, tc := range []struct {
		command string
		message string
	}{
		{"generate-leaderboards", "failed to generate leaderboards"},
		{"send-weekly-reports", "failed to send weekly reports"},
	} {
		output, err := app.command(ctx, tc.command).CombinedOutput()
		var exitErr *exec.ExitError
		require.ErrorAs(t, err, &exitErr, "%s", output)
		require.Equal(t, 1, exitErr.ExitCode(), "%s", output)
		require.Contains(t, string(output), tc.message)
	}

	app.run(t, "migrate")
	var exists bool
	require.NoError(t, db.QueryRow(ctx, `SELECT to_regclass('users') IS NOT NULL AND to_regclass('river_job') IS NULL`).Scan(&exists))
	require.True(t, exists)
	var cutoff string
	err := db.QueryRow(ctx, `SELECT value FROM key_string_values WHERE key=$1`, models.SummaryCutoverKey).Scan(&cutoff)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	app.run(t, "migrate", "--all")
	require.NoError(t, db.QueryRow(ctx, `SELECT value FROM key_string_values WHERE key=$1`, models.SummaryCutoverKey).Scan(&cutoff))
	require.Equal(t, "0", cutoff)

	app.run(t, "migrate-jobs")
	require.NoError(t, db.QueryRow(ctx, `SELECT to_regclass('river_job') IS NOT NULL`).Scan(&exists))
	require.True(t, exists)

	_, err = db.Exec(ctx, `INSERT INTO users
		(id, email, location, public_leaderboard, reports_weekly, has_data, last_logged_in_at)
		VALUES ($1, $2, 'UTC', false, true, true, now() - interval '4 months'),
		       ('inactive-user', 'inactive@example.test', 'UTC', false, false, false, now() - interval '4 months'),
		       ('recent-user', 'recent@example.test', 'UTC', false, false, false, now())`,
		commandTestUser, commandTestEmail)
	require.NoError(t, err)

	var oldSummaryID int64
	require.NoError(t, db.QueryRow(ctx, `INSERT INTO summaries (user_id, from_time, to_time)
		VALUES ($1, now() - interval '3 days', now() - interval '2 days') RETURNING id`, commandTestUser).Scan(&oldSummaryID))
	app.run(t, "regenerate-summaries")
	require.NoError(t, db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM summaries WHERE id=$1)`, oldSummaryID).Scan(&exists))
	require.True(t, exists, "the standalone command should queue regeneration")
	require.NoError(t, db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM river_job WHERE kind = 'regenerate_summaries' AND args->>'user_id' = $1)`, commandTestUser).Scan(&exists))
	require.True(t, exists)

	err, weekStart, _ := helpers.ResolveIntervalTZ(models.IntervalPreviousWeek, time.UTC)
	require.NoError(t, err)
	activityStart := weekStart.Add(12 * time.Hour)
	for i := 0; i < 2; i++ {
		_, err = db.Exec(ctx, `INSERT INTO heartbeats (user_id, entity, type, project, category, language, time, hash)
			VALUES ($1, 'main.go', 'file', 'wakana', 'coding', 'Go', $2, $3)`,
			commandTestUser, activityStart.Add(time.Duration(i)*90*time.Second), fmt.Sprintf("test-heartbeat-%d", i))
		require.NoError(t, err)
	}

	app.run(t, "generate-leaderboards")
	requireWeeklyLeaderboard(t, ctx, db)

	app.run(t, "send-weekly-reports")
	requireCommandReport(t, inbox)
	var count int
	require.NoError(t, db.QueryRow(ctx, `SELECT count(*) FROM user_reports_sent`).Scan(&count))
	require.Equal(t, 1, count)
	_, err = db.Exec(ctx, `DELETE FROM user_reports_sent WHERE user_id=$1`, commandTestUser)
	require.NoError(t, err)

	// The standalone command should run the scheduled startup job without an HTTP server.
	worker := app.start(t, "start-jobs")
	waitFor(t, worker, "weekly report job", func(ctx context.Context) error {
		return requireCompletedJob(ctx, db, `SELECT state::text FROM river_job WHERE kind='weekly_reports' ORDER BY id DESC LIMIT 1`)
	})
	requireCommandReport(t, inbox)
	waitFor(t, worker, "summary regeneration", func(ctx context.Context) error {
		return requireCompletedJob(ctx, db, `SELECT state::text FROM river_job WHERE kind='regenerate_summaries' ORDER BY id DESC LIMIT 1`)
	})
	require.NoError(t, db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM summaries WHERE id=$1)`, oldSummaryID).Scan(&exists))
	require.False(t, exists, "the River worker should replace the existing summary")

	poolConfig, err := pgxpool.ParseConfig(app.dsn)
	require.NoError(t, err)
	// PGlite shares backend state between connections, so avoid named statements
	// in this enqueue-only client while retaining typed JSON parameters.
	poolConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeCacheDescribe
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	require.NoError(t, err)
	enqueueAndWait := func(args river.JobArgs) {
		t.Helper()
		inserted, err := client.Insert(ctx, args, &river.InsertOpts{MaxAttempts: 1})
		require.NoError(t, err)
		waitFor(t, worker, args.Kind(), func(ctx context.Context) error {
			return requireCompletedJob(ctx, db, `SELECT state::text FROM river_job WHERE id=$1`, inserted.Job.ID)
		})
	}

	_, err = db.Exec(ctx, `DELETE FROM leaderboard_items`)
	require.NoError(t, err)
	enqueueAndWait(api.LeaderboardArgs{})
	requireWeeklyLeaderboard(t, ctx, db)

	enqueueAndWait(api.AggregationArgs{})
	waitFor(t, worker, "persisted daily summaries", func(ctx context.Context) error {
		var exists bool
		if err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM summaries WHERE user_id=$1)`, commandTestUser).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("expected summaries for %s", commandTestUser)
		}
		return nil
	})

	_, err = db.Exec(ctx, `INSERT INTO heartbeats (user_id, entity, time, hash)
		VALUES ($1, 'old.go', now() - interval '4 months', 'expired-heartbeat')`, commandTestUser)
	require.NoError(t, err)
	require.NoError(t, db.QueryRow(ctx, `INSERT INTO summaries (user_id, from_time, to_time)
		VALUES ($1, now() - interval '4 months', now() - interval '4 months' + interval '1 day')
		RETURNING id`, commandTestUser).Scan(&oldSummaryID))
	enqueueAndWait(api.HousekeepingInactiveUsersArgs{})
	var hashes []string
	require.NoError(t, db.QueryRow(ctx, `SELECT array_agg(hash ORDER BY hash) FROM heartbeats WHERE user_id=$1`, commandTestUser).Scan(&hashes))
	require.Equal(t, []string{"expired-heartbeat", "test-heartbeat-0", "test-heartbeat-1"}, hashes)
	var recentSummaryExists bool
	require.NoError(t, db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM summaries WHERE id=$1),
		EXISTS (SELECT 1 FROM summaries WHERE user_id=$2 AND id<>$1)`, oldSummaryID, commandTestUser).Scan(&exists, &recentSummaryExists))
	require.True(t, exists, "inactive-account cleanup should retain older summaries")
	require.True(t, recentSummaryExists, "inactive-account cleanup should retain recent summaries")

	rows, err := db.Query(ctx, `SELECT id FROM users ORDER BY id`)
	require.NoError(t, err)
	users, err := pgx.CollectRows(rows, pgx.RowTo[string])
	require.NoError(t, err)
	require.Equal(t, []string{commandTestUser, "recent-user"}, users)
}

func TestInsightsStartupWorker(t *testing.T) {
	app := prepareApp(t, nil, "WAKAPI_DB_MAX_CONNECTIONS=1")
	app.run(t, "migrate", "--all")
	app.run(t, "migrate-jobs")
	db := app.connect(t)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_, err := db.Exec(ctx, `INSERT INTO users (id, email, location) VALUES
		('missing-insights', 'missing-insights@example.test', 'UTC'),
		('expired-insights', 'expired-insights@example.test', 'UTC')`)
	require.NoError(t, err)
	_, err = db.Exec(ctx, `INSERT INTO key_string_values (key, value)
		VALUES ($1, '{"timezone":"UTC","expires_at":"2000-01-01T00:00:00Z"}')`, config.KeyInsightsPrefix+"expired-insights")
	require.NoError(t, err)

	worker := app.start(t, "start-jobs")
	waitFor(t, worker, "Insights startup job", func(ctx context.Context) error {
		return requireCompletedJob(ctx, db, `SELECT state::text FROM river_job WHERE kind='refresh_insights' ORDER BY id DESC LIMIT 1`)
	})
	for _, id := range []string{"missing-insights", "expired-insights"} {
		var dayCount int
		var expires time.Time
		err := db.QueryRow(ctx, `SELECT jsonb_array_length(value::jsonb->'activity'->'days'),
			(value::jsonb->>'expires_at')::timestamptz
			FROM key_string_values WHERE key = $1`, config.KeyInsightsPrefix+id).Scan(&dayCount, &expires)
		require.NoError(t, err)
		require.Equal(t, 365, dayCount)
		require.True(t, expires.After(time.Now()))
	}
}

func requireCompletedJob(ctx context.Context, db *pgx.Conn, query string, args ...any) error {
	var state string
	if err := db.QueryRow(ctx, query, args...).Scan(&state); err != nil {
		return err
	}
	if state != "completed" {
		return fmt.Errorf("job state is %q", state)
	}
	return nil
}

func requireWeeklyLeaderboard(t *testing.T, ctx context.Context, db *pgx.Conn) {
	t.Helper()
	var total int64
	require.NoError(t, db.QueryRow(ctx, `SELECT total FROM leaderboard_items WHERE user_id=$1
		AND interval='previous_week' AND "by" IS NULL`, commandTestUser).Scan(&total))
	require.Equal(t, int64(90*time.Second), total)
	require.NoError(t, db.QueryRow(ctx, `SELECT total FROM leaderboard_items WHERE user_id=$1
		AND interval='previous_week' AND "by"=$2 AND key='Go'`, commandTestUser, models.SummaryLanguage).Scan(&total))
	require.Positive(t, total)
}

func requireCommandReport(t *testing.T, inbox <-chan capturedMail) {
	t.Helper()
	select {
	case message := <-inbox:
		require.Equal(t, commandTestEmail, message.recipient)
		require.Contains(t, message.data, "Subject:")
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for the weekly report")
	}
}
