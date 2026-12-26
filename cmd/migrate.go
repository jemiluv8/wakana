package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	conf "github.com/muety/wakapi/config"
	"github.com/muety/wakapi/internal/utilities"
	"github.com/muety/wakapi/migrations"
)

var (
	migrateAll bool
	migrateCmd = &cobra.Command{
		Use:   "migrate",
		Short: "Run database schema migrations",
		Long:  "Run database schema migrations. Pass --all to include pre- and post-migrations.",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runMigrations(migrateAll)
		},
	}
)

func init() {
	rootCmd.AddCommand(migrateCmd)

	migrateCmd.Flags().StringVar(&cfgFile, "config", conf.DefaultConfigPath, fmt.Sprintf("config file (default is %s)", conf.DefaultConfigPath))
	migrateCmd.Flags().BoolVar(&migrateAll, "all", false, "Run pre- and post-migrations along with schema migrations")
}

func runMigrations(all bool) error {
	config := conf.Load(cfgFile, "0.00.01")
	db, sqlDB, err := utilities.InitDB(config)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer sqlDB.Close()
	if all {
		migrations.Run(db, config)
		return nil
	}

	migrations.RunSchemaMigrations(db, config)
	return nil
}
