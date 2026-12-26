package jobs

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/muety/wakapi/config"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

// Cron schedules for River periodic jobs
var EVERY_MONDAY_MORNING, _ = cron.ParseStandard("CRON_TZ=UTC 0 6 * * 1")  // Monday 6 AM
var EVERY_SUNDAY_MIDNIGHT, _ = cron.ParseStandard("CRON_TZ=UTC 0 0 * * 0") // Sunday midnight
var DAILY_AGGREGATION, _ = cron.ParseStandard("CRON_TZ=UTC 15 2 * * *")    // 2:15 AM daily
var WEEKLY_HOUSEKEEPING, _ = cron.ParseStandard("CRON_TZ=UTC 0 6 * * 0")   // 6 AM Sunday

type Jobs struct {
	DB *gorm.DB
}

func newRiverPool(ctx context.Context, appConf *config.Config) (*pgxpool.Pool, error) {
	poolConfig, err := pgxpool.ParseConfig(appConf.GetPgConnectionString())
	if err != nil {
		return nil, err
	}
	poolConfig.ConnConfig.RuntimeParams["timezone"] = "UTC"
	// River binds JSON parameters as bytes and needs the extended protocol to
	// use the server's parameter types.
	if poolConfig.ConnConfig.DefaultQueryExecMode == pgx.QueryExecModeSimpleProtocol {
		poolConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeCacheStatement
	}
	return pgxpool.NewWithConfig(ctx, poolConfig)
}

func RiverMigrate(appConf *config.Config) error {
	ctx := context.Background()

	dbPool, err := newRiverPool(ctx, appConf)
	if err != nil {
		fmt.Println("Failed to get db connection:", err)
		return err
	}
	defer dbPool.Close()

	driver := riverpgxv5.New(dbPool)
	migrator, err := rivermigrate.New(driver, &rivermigrate.Config{})
	if err != nil {
		fmt.Println("failed to create migrator:", err)
		return err
	}

	printVersions := func(res *rivermigrate.MigrateResult) {
		for _, version := range res.Versions {
			fmt.Printf("Migrated [%s] version %d\n", strings.ToUpper(string(res.Direction)), version.Version)
		}
	}

	// Migrate to version 3. An actual call may want to omit all MigrateOpts,
	// which will default to applying all available up migrations.
	res, err := migrator.Migrate(ctx, rivermigrate.DirectionUp, &rivermigrate.MigrateOpts{
		MaxSteps: 10,
	})
	if err != nil {
		return err
	}
	printVersions(res)
	return nil
}

// creates a river client against the db, registers workers and periodic jobs. requires at least one worker to be registered
func NewRiverClient(ctx context.Context, workers *river.Workers, appConf *config.Config) (*river.Client[pgx.Tx], error) {
	dbPool, err := newRiverPool(ctx, appConf)
	if err != nil {
		fmt.Println("failed to connect to database:", err)
		return nil, err
	}

	riverClient, err := river.NewClient(riverpgxv5.New(dbPool), &river.Config{
		Queues: map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: 5},
		},
		Workers: workers,
	})
	if err != nil {
		return nil, err
	}
	return riverClient, nil
}
