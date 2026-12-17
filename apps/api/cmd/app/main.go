// Command app is the Tiny Habit Club API.
//
// @title        Tiny Habit Club API
// @version      0.1.0
// @description  Backend for Tiny Habit Club (MVP).
// @BasePath     /
package main

import (
	"os"

	"github.com/spf13/cobra"
)

func main() {
	root := &cobra.Command{
		Use:   "app",
		Short: "Tiny Habit Club API",
	}
	root.AddCommand(newServeCmd(), newMigrateCmd(), newAdminCmd())
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
