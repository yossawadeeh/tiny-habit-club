package repository

import (
	"context"

	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
)

// ChatRepository stores the club's chat messages (task 040, F10). A message
// is written in one transaction: LockClub, check the sender is still a member
// and that the client's id is new, then Append.
type ChatRepository interface {
	// LockClub locks the club row until the transaction ends, the same lock
	// every writer of the club takes first (ClubStreamEventRepository), so a
	// member leaving and their message queue in one order. ErrClubGone if the
	// club no longer exists.
	LockClub(ctx context.Context, clubID uint) error
	// FindByClientID returns the user's message in the club with the client's
	// id, or ErrNotFound.
	FindByClientID(ctx context.Context, clubID, userID uint, clientMsgID string) (*models.ChatMessage, error)
	// Append gives m the club's next seq and inserts it. Call after LockClub:
	// the lock is held until commit, so seq order is commit order.
	// ErrClubGone if the club was deleted.
	Append(ctx context.Context, m *models.ChatMessage) error
	// LastSeq returns the club's latest seq (0 before the first message).
	// ErrClubGone if the club no longer exists.
	LastSeq(ctx context.Context, clubID uint) (int64, error)
	// After returns up to limit messages of the club with seq > seq, oldest first.
	After(ctx context.Context, clubID uint, seq int64, limit int) ([]composeModel.ChatMessageRow, error)
	// Before returns the latest limit messages of the club with seq < before
	// (every message when before is 0), oldest first.
	Before(ctx context.Context, clubID uint, before int64, limit int) ([]composeModel.ChatMessageRow, error)
}
