package main

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/infrastructure/database"
	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/utils"
)

// newAdminCmd groups what the admin runs on the server (US-12.1): no admin UI.
func newAdminCmd() *cobra.Command {
	admin := &cobra.Command{Use: "admin", Short: "Admin tasks run on the server"}
	admin.AddCommand(newResetPasswordCmd())
	return admin
}

func newResetPasswordCmd() *cobra.Command {
	var email string
	cmd := &cobra.Command{
		Use:   "reset-password --email <email>",
		Short: "Set a temporary password, sign out every session, and require a new password at next login (US-12.1)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config.NewConfig()
			if err != nil {
				return err
			}
			db, err := database.Open(cfg)
			if err != nil {
				return err
			}
			uc := usecase.NewAdminUsecase(repository.NewUserRepository(db), repository.NewSessionRepository(db), utils.NewSystemClock())
			return resetPassword(cmd.Context(), uc, email, cmd.OutOrStdout())
		},
	}
	cmd.Flags().StringVar(&email, "email", "", "the user's email")
	_ = cmd.MarkFlagRequired("email")
	return cmd
}

// resetPassword prints the temporary password once; it is not stored or logged.
func resetPassword(ctx context.Context, uc usecase.AdminUsecase, email string, out io.Writer) error {
	if ctx == nil {
		ctx = context.Background()
	}
	temp, err := uc.ResetPassword(ctx, email)
	if errors.Is(err, usecase.ErrUserNotFound) {
		return fmt.Errorf("no user with email %q", email)
	}
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Temporary password for %s: %s\nAll sessions were signed out. Give it to the user out of band; they must set a new password after logging in.\n", email, temp)
	return err
}
