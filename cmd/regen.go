package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	conf "github.com/muety/wakapi/config"
	"github.com/muety/wakapi/internal/api"
	"github.com/muety/wakapi/internal/utilities"
)

var regenCmd = &cobra.Command{
	Use:   "regenerate-summaries",
	Short: "queues summary regeneration",
	Long:  `queues summary regeneration.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return regenerateAllSummaries(cmd.Context())
	},
}

func init() {
	rootCmd.AddCommand(regenCmd)

	regenCmd.Flags().StringVar(&cfgFile, "config", conf.DefaultConfigPath, fmt.Sprintf("config file (default is %s)", conf.DefaultConfigPath))
}

func regenerateAllSummaries(ctx context.Context) error {
	config := conf.Load(cfgFile, "0.00.01")
	db, sqlDB, err := utilities.InitDB(config)

	if err != nil {
		return fmt.Errorf("could not connect to database: %w", err)
	}

	defer sqlDB.Close()

	apiInstance := api.NewAPIv1(config, db)

	fmt.Println("Queueing summary regeneration...")

	return apiInstance.RegenerateAllUserSummaries(ctx)
}
