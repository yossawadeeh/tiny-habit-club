package usecase

import (
	"context"
	"errors"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/utils"
)

var ErrClubOwnerCannotLeave = apperror.Forbidden("CLUB_OWNER_CANNOT_LEAVE",
	"เจ้าของ Club ออกจาก Club ไม่ได้ ถ้าไม่อยากอยู่ต่อ ให้ลบ Club แทน")

type membershipUsecase struct {
	clubs   repository.ClubRepository
	members repository.MembershipRepository
	clock   utils.Clock
	cfg     *config.Config
}

// NewMembershipUsecase returns the MembershipUsecase.
func NewMembershipUsecase(cfg *config.Config, clubs repository.ClubRepository, members repository.MembershipRepository, clock utils.Clock) MembershipUsecase {
	return &membershipUsecase{clubs: clubs, members: members, clock: clock, cfg: cfg}
}

func (u *membershipUsecase) Leave(ctx context.Context, userID uint, clubPublicID string) error {
	club, err := u.clubs.FindForMember(ctx, clubPublicID, userID, utils.Today(u.clock, u.cfg.Location))
	if errors.Is(err, repository.ErrNotFound) {
		return ErrClubNotFound
	}
	if err != nil {
		return apperror.Internal(err)
	}
	if club.Role == models.RoleOwner {
		return ErrClubOwnerCannotLeave
	}
	err = u.members.Leave(ctx, club.Club.ID, userID, u.clock.Now())
	if errors.Is(err, repository.ErrNotFound) { // left in another tab a moment ago
		return ErrClubNotFound
	}
	if err != nil {
		return apperror.Internal(err)
	}
	return nil
}
