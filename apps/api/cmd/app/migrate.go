package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/infrastructure/database"
)

func newMigrateCmd() *cobra.Command {
	return &cobra.Command{
		Use:       "migrate [up|down]",
		Short:     "Apply all migrations (up) or roll back one step (down)",
		Args:      cobra.ExactArgs(1),
		ValidArgs: []string{"up", "down"},
		RunE: func(_ *cobra.Command, args []string) error {
			cfg, err := config.NewConfig()
			if err != nil {
				return err
			}
			if err := database.Migrate(cfg, args[0]); err != nil {
				return fmt.Errorf("migrate %s: %w", args[0], err)
			}
			fmt.Printf("migrate %s: done\n", args[0])
			return nil
		},
	}
}
