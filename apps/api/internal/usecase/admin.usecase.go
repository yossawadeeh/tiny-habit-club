package usecase

import "context"

// AdminUsecase holds what the admin runs from the server's command line
// (US-12.1): there is no admin UI.
type AdminUsecase interface {
	// ResetPassword sets a random temporary password for the user with that
	// email, signs out all their sessions and flags that they must set a new
	// password after logging in. It returns the temporary password, to give
	// the user out of band (AC5). USER_NOT_FOUND if no user has that email.
	ResetPassword(ctx context.Context, email string) (string, error)
}
