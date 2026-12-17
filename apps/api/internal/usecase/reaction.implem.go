package usecase

import (
	"context"
	"errors"
	"strconv"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/utils"
)

var ErrReactionEmojiInvalid = apperror.BadRequest("REACTION_EMOJI_INVALID", "เลือก Reaction ได้เฉพาะ 🔥 👏 💪 ❤️ 🎉")

type reactionUsecase struct {
	clubs      repository.ClubRepository
	checkIns   repository.CheckInRepository
	reactions  repository.ReactionRepository
	activities repository.ActivityRepository
	stream     *ClubEventLog
	clock      utils.Clock
}

// NewReactionUsecase returns the ReactionUsecase. A change, the feed item
// that goes with it and the stream event are written in one transaction under
// the club's lock (ClubEventLog.Record), like the check-in's own (task 021).
func NewReactionUsecase(clubs repository.ClubRepository, checkIns repository.CheckInRepository,
	reactions repository.ReactionRepository, activities repository.ActivityRepository, stream *ClubEventLog,
	clock utils.Clock) ReactionUsecase {
	return &reactionUsecase{clubs: clubs, checkIns: checkIns, reactions: reactions, activities: activities,
		stream: stream, clock: clock}
}

func (u *reactionUsecase) Set(ctx context.Context, userID uint, clubPublicID, checkInPublicID, emoji string) (*ReactionSummary, error) {
	emoji, ok := models.NormalizeReactionEmoji(emoji)
	if !ok {
		return nil, ErrReactionEmojiInvalid
	}
	clubID, c, err := u.target(ctx, userID, clubPublicID, checkInPublicID)
	if err != nil {
		return nil, err
	}
	now := u.clock.Now()
	var sum *ReactionSummary
	err = u.stream.Record(ctx, clubID, func(ctx context.Context) (*StreamChange, error) {
		if c, err = u.recheck(ctx, clubID, userID, checkInPublicID); err != nil {
			return nil, err
		}
		if cur, err := u.reactions.Find(ctx, c.ID, userID); err == nil && cur.Emoji == emoji {
			// Nothing to change, nothing to tell.
			sum, err = u.summary(ctx, c.ID, userID)
			return nil, err
		} else if err != nil && !errors.Is(err, repository.ErrNotFound) {
			return nil, err
		}
		r := &models.Reaction{CheckInID: c.ID, UserID: userID, Emoji: emoji, CreatedAt: now, UpdatedAt: now}
		if err := u.reactions.Upsert(ctx, r); err != nil {
			return nil, err
		}
		fields := map[string]string{"checkInId": c.PublicID}
		// The member's item is made once and edited in place when the emoji
		// changes (its emoji is read from the reaction). Your own check-in
		// makes none (US-9.1 AC1, [C #37]).
		if c.UserID != userID {
			itemID, err := u.activities.ReactionActivityID(ctx, r.ID)
			if errors.Is(err, repository.ErrNotFound) {
				a := &models.Activity{ClubID: clubID, ActorID: userID, Type: models.ActivityReaction,
					CheckInID: &c.ID, ReactionID: &r.ID, CreatedAt: now}
				if err = u.activities.Create(ctx, a); err == nil {
					itemID = a.ID
				}
			}
			if err != nil {
				return nil, err
			}
			fields["activityId"] = strconv.FormatUint(uint64(itemID), 10)
		}
		if err := u.addCheckInItem(ctx, c.ID, fields); err != nil {
			return nil, err
		}
		if sum, err = u.summary(ctx, c.ID, userID); err != nil {
			return nil, err
		}
		return &StreamChange{Type: models.StreamReactionSet, ActorID: userID, Fields: fields}, nil
	})
	if err != nil {
		return nil, mapReactionErr(err)
	}
	return sum, nil
}

func (u *reactionUsecase) Remove(ctx context.Context, userID uint, clubPublicID, checkInPublicID string) (*ReactionSummary, error) {
	clubID, c, err := u.target(ctx, userID, clubPublicID, checkInPublicID)
	if err != nil {
		return nil, err
	}
	var sum *ReactionSummary
	err = u.stream.Record(ctx, clubID, func(ctx context.Context) (*StreamChange, error) {
		if c, err = u.recheck(ctx, clubID, userID, checkInPublicID); err != nil {
			return nil, err
		}
		r, err := u.reactions.Find(ctx, c.ID, userID)
		if errors.Is(err, repository.ErrNotFound) {
			// Already taken back (another tab): nothing changed.
			sum, err = u.summary(ctx, c.ID, userID)
			return nil, err
		}
		if err != nil {
			return nil, err
		}
		fields := map[string]string{"checkInId": c.PublicID}
		// The item goes first: it leaves no trace of the reaction (US-9.1 AC1).
		itemID, err := u.activities.DeleteForReaction(ctx, r.ID)
		if err == nil {
			fields["activityId"] = strconv.FormatUint(uint64(itemID), 10)
		} else if !errors.Is(err, repository.ErrNotFound) { // none for your own check-in
			return nil, err
		}
		if err := u.reactions.Delete(ctx, c.ID, userID); err != nil && !errors.Is(err, repository.ErrNotFound) {
			return nil, err
		}
		if err := u.addCheckInItem(ctx, c.ID, fields); err != nil {
			return nil, err
		}
		if sum, err = u.summary(ctx, c.ID, userID); err != nil {
			return nil, err
		}
		return &StreamChange{Type: models.StreamReactionDeleted, ActorID: userID, Fields: fields}, nil
	})
	if err != nil {
		return nil, mapReactionErr(err)
	}
	return sum, nil
}

// addCheckInItem names the check-in's own feed item, the one whose reaction
// counts changed, so open feeds fetch it again.
func (u *reactionUsecase) addCheckInItem(ctx context.Context, checkInID uint, fields map[string]string) error {
	id, err := u.activities.CheckInActivityID(ctx, checkInID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	fields["checkInActivityId"] = strconv.FormatUint(uint64(id), 10)
	return nil
}

// target returns the club's id and the check-in: the user must be an active
// member, and the check-in must belong to that club. Anything else looks
// like it does not exist (E12).
func (u *reactionUsecase) target(ctx context.Context, userID uint, clubPublicID, checkInPublicID string) (uint, *models.CheckIn, error) {
	clubID, err := u.clubs.MemberClubID(ctx, clubPublicID, userID)
	if errors.Is(err, repository.ErrNotFound) {
		return 0, nil, ErrClubNotFound
	}
	if err != nil {
		return 0, nil, apperror.Internal(err)
	}
	c, err := u.checkIns.FindInClub(ctx, clubID, checkInPublicID)
	if errors.Is(err, repository.ErrNotFound) {
		return 0, nil, ErrCheckInNotFound
	}
	if err != nil {
		return 0, nil, apperror.Internal(err)
	}
	return clubID, c, nil
}

// recheck is target again under the club's lock: while waiting for it the
// member may have left (BR-M6) or the check-in been cancelled (E10).
func (u *reactionUsecase) recheck(ctx context.Context, clubID, userID uint, checkInPublicID string) (*models.CheckIn, error) {
	active, err := u.clubs.IsActiveMember(ctx, clubID, userID)
	if err != nil {
		return nil, err
	}
	if !active {
		return nil, ErrClubNotFound
	}
	c, err := u.checkIns.FindInClub(ctx, clubID, checkInPublicID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrCheckInNotFound
	}
	return c, err
}

func mapReactionErr(err error) error {
	if _, ok := apperror.As(err); ok {
		return err
	}
	return mapStreamErr(err)
}

// summary is read inside the club's lock, in the transaction that made the
// change, so a response shows exactly this request's result (no later change).
func (u *reactionUsecase) summary(ctx context.Context, checkInID, userID uint) (*ReactionSummary, error) {
	rows, err := u.reactions.ListForCheckIns(ctx, []uint{checkInID})
	if err != nil {
		return nil, err
	}
	s := SummarizeReactions(rows, userID)
	return &s, nil
}
