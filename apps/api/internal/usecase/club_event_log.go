package usecase

import (
	"context"
	"encoding/json"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/shared/events"
	"tiny-habit-club/api/shared/utils"
)

// StreamChange is the event a change of a club logs for the club's stream.
// Fields carry IDs only; memberId (the actor's public ID) is added by Record.
type StreamChange struct {
	Type    string
	ActorID uint
	Fields  map[string]string
	// AfterCommit, if set, runs after the commit and before the event is
	// published: a member who left loses their streams first, so they don't
	// get the event about it (task 049).
	AfterCommit func()
}

// ClubEventLog writes club changes and their stream event in one transaction
// and tells open streams after the commit (task 020). Real-time is only a
// notification channel: streams send the event, clients refetch the data.
type ClubEventLog struct {
	tx    repository.Transactor
	log   repository.ClubStreamEventRepository
	users repository.UserRepository
	hub   *events.ClubStreamHub
	clock utils.Clock
}

// NewClubEventLog returns the ClubEventLog.
func NewClubEventLog(tx repository.Transactor, log repository.ClubStreamEventRepository, users repository.UserRepository,
	hub *events.ClubStreamHub, clock utils.Clock) *ClubEventLog {
	return &ClubEventLog{tx: tx, log: log, users: users, hub: hub, clock: clock}
}

// Record locks the club, runs change and, if change returns an event, logs it
// with the club's next seq, all in one transaction; then publishes it. change
// returns nil when nothing changed. Errors from change are returned as is;
// repository.ErrClubGone if the club was deleted.
func (l *ClubEventLog) Record(ctx context.Context, clubID uint, change func(ctx context.Context) (*StreamChange, error)) error {
	var published *events.ClubEvent
	var afterCommit func()
	err := l.tx.InTx(ctx, func(ctx context.Context) error {
		if err := l.log.LockClub(ctx, clubID); err != nil {
			return err
		}
		c, err := change(ctx)
		if err != nil || c == nil {
			return err
		}
		payload, err := l.payload(ctx, c)
		if err != nil {
			return err
		}
		ev, err := l.log.Append(ctx, clubID, c.Type, payload, l.clock.Now())
		if err != nil {
			return err
		}
		published = &events.ClubEvent{ClubID: clubID, Seq: ev.Seq, Type: ev.Type, Data: payload}
		afterCommit = c.AfterCommit
		return nil
	})
	if err == nil && published != nil {
		if afterCommit != nil {
			afterCommit()
		}
		l.hub.Publish(*published)
	}
	return err
}

func (l *ClubEventLog) payload(ctx context.Context, c *StreamChange) ([]byte, error) {
	fields := make(map[string]string, len(c.Fields)+1)
	for k, v := range c.Fields {
		fields[k] = v
	}
	if c.ActorID != 0 {
		u, err := l.users.FindByID(ctx, c.ActorID)
		if err != nil {
			return nil, err
		}
		fields["memberId"] = u.PublicID
	}
	return json.Marshal(fields)
}
