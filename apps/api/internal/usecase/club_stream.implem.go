package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"go.uber.org/zap"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/events"
	"tiny-habit-club/api/shared/utils"
)

const (
	// A client that missed more than this, or whose first missed event is
	// older than streamMaxGap, reloads everything instead (US-9.1 AC5).
	streamMaxReplay = 100
	streamMaxGap    = 10 * time.Minute
	// Stream events are kept a day (plan approved 18 Dec 2026); the
	// permanent feed is task 021's activities.
	streamRetention    = 24 * time.Hour
	streamCleanupEvery = time.Hour
)

var emptyJSON = []byte("{}")

type clubStreamUsecase struct {
	cfg       *config.Config
	clubs     repository.ClubRepository
	log       repository.ClubStreamEventRepository
	hub       *events.ClubStreamHub
	sessions  SessionChecker
	clock     utils.Clock
	logger    *zap.Logger
	heartbeat time.Duration
	newTicker func(time.Duration) (<-chan time.Time, func())
}

// NewClubStreamUsecase returns the ClubStreamUsecase.
func NewClubStreamUsecase(cfg *config.Config, clubs repository.ClubRepository, log repository.ClubStreamEventRepository,
	hub *events.ClubStreamHub, sessions SessionChecker, clock utils.Clock, logger *zap.Logger) ClubStreamUsecase {
	heartbeat := cfg.SSEHeartbeat
	if heartbeat <= 0 {
		heartbeat = 25 * time.Second
	}
	return &clubStreamUsecase{cfg: cfg, clubs: clubs, log: log, hub: hub, sessions: sessions, clock: clock, logger: logger,
		heartbeat: heartbeat, newTicker: realTicker}
}

func realTicker(d time.Duration) (<-chan time.Time, func()) {
	t := time.NewTicker(d)
	return t.C, t.Stop
}

func (u *clubStreamUsecase) Open(ctx context.Context, p utils.Principal, accessToken, clubPublicID, lastEventID string) (ClubStream, error) {
	club, err := u.clubs.FindForMember(ctx, clubPublicID, p.UserID, utils.Today(u.clock, u.cfg.Location))
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrClubNotFound
	}
	if err != nil {
		return nil, apperror.Internal(err)
	}
	// Subscribe before reading the log: an event committed meanwhile comes
	// from both, and the stream drops the copy by its seq.
	s := &clubStream{u: u, sub: u.hub.Subscribe(club.Club.ID, p.UserID, p.SessionPublicID),
		clubID: club.Club.ID, userID: p.UserID, token: accessToken}
	// Check again now that the stream is subscribed: access that ended after
	// the check above was published before the subscription and would only
	// be noticed at the next heartbeat (RT-S5, task 049).
	if ok, err := u.clubs.IsActiveMember(ctx, club.Club.ID, p.UserID); err != nil || !ok {
		s.Close()
		if err != nil {
			return nil, apperror.Internal(err)
		}
		return nil, ErrClubNotFound
	}
	if err := s.start(ctx, lastEventID); err != nil {
		s.Close()
		if errors.Is(err, repository.ErrClubGone) {
			return nil, ErrClubNotFound
		}
		return nil, apperror.Internal(err)
	}
	return s, nil
}

func (u *clubStreamUsecase) CleanupLog(ctx context.Context) (int64, error) {
	return u.log.DeleteBefore(ctx, u.clock.Now().Add(-streamRetention))
}

func (u *clubStreamUsecase) RunCleanup(ctx context.Context) {
	tick, stop := realTicker(streamCleanupEvery)
	defer stop()
	for {
		if _, err := u.CleanupLog(ctx); err != nil && ctx.Err() == nil {
			u.logger.Error("club stream cleanup failed", zap.Error(err))
		}
		select {
		case <-ctx.Done():
			return
		case <-tick:
		}
	}
}

// clubStream is one open stream. last is the seq of the last event the client
// has (sent, or known from Last-Event-ID): only seq last+1 may come next.
type clubStream struct {
	u      *clubStreamUsecase
	sub    *events.ClubSubscription
	clubID uint
	userID uint
	token  string

	last   int64
	reset  bool
	replay []models.ClubStreamEvent
}

// start decides what goes first: nothing (new connection), the missed
// events, or reset when they can't all be sent (RT-S4).
func (s *clubStream) start(ctx context.Context, lastEventID string) error {
	current, err := s.u.log.LastSeq(ctx, s.clubID)
	if err != nil {
		return err
	}
	if lastEventID == "" {
		s.last = current
		return nil
	}
	seq, err := strconv.ParseInt(lastEventID, 10, 64)
	if err != nil || seq < 0 || seq > current {
		s.last, s.reset = current, true
		return nil
	}
	missed, err := s.u.log.After(ctx, s.clubID, seq, streamMaxReplay+1)
	if err != nil {
		return err
	}
	if !s.canReplay(seq, current, missed) {
		s.last, s.reset = current, true
		return nil
	}
	s.last, s.replay = seq, missed
	return nil
}

func (s *clubStream) canReplay(seq, current int64, missed []models.ClubStreamEvent) bool {
	switch {
	case len(missed) == 0:
		return current == seq // otherwise they were deleted (older than kept)
	case len(missed) > streamMaxReplay, missed[0].Seq != seq+1:
		return false
	default:
		return s.u.clock.Now().Sub(missed[0].CreatedAt) <= streamMaxGap
	}
}

func (s *clubStream) Close() { s.sub.Close() }

func (s *clubStream) Run(ctx context.Context, w StreamWriter) error {
	defer s.Close()
	err := s.run(ctx, w)
	if errors.Is(err, errStreamClosed) {
		return s.ended(w)
	}
	return err
}

// errStreamClosed: the subscription closed before a write. Nothing more is
// sent but the reason, if access was lost (a revoked member gets no queued
// event, not even their own member.left).
var errStreamClosed = errors.New("stream closed")

// emit writes an event unless the stream was closed meanwhile.
func (s *clubStream) emit(w StreamWriter, id int64, typ string, data []byte) error {
	select {
	case <-s.sub.Closed():
		return errStreamClosed
	default:
	}
	return w.Event(id, typ, data)
}

func (s *clubStream) run(ctx context.Context, w StreamWriter) error {
	if s.reset {
		if err := s.emit(w, s.last, StreamEventReset, emptyJSON); err != nil {
			return err
		}
	}
	if err := s.send(w, s.replay); err != nil {
		return err
	}
	s.replay = nil
	if err := s.emit(w, s.last, StreamEventReady, emptyJSON); err != nil {
		return err
	}
	tick, stop := s.u.newTicker(s.u.heartbeat)
	defer stop()
	for {
		// Lost access goes first: events still buffered are not sent after it.
		select {
		case <-s.sub.Closed():
			return errStreamClosed
		default:
		}
		select {
		case <-ctx.Done():
			return nil
		case <-s.sub.Closed():
			return errStreamClosed
		case ev := <-s.sub.Events():
			if err := s.deliver(ctx, w, ev); err != nil {
				return err
			}
		case <-s.sub.Lagged():
			if err := s.catchUp(ctx, w); err != nil {
				return err
			}
		case <-tick:
			// The session is checked on every heartbeat: a password reset by
			// the admin CLI (task 043) runs in another process and can't
			// publish SessionsRevoked; an expired access token ends the
			// stream too, and the client refreshes and resumes (RT-S7).
			if !s.stillAllowed(ctx) {
				return nil
			}
			if err := w.Comment("heartbeat"); err != nil {
				return err
			}
		}
	}
}

// ended tells the client why the stream ends, if it lost access: it left or
// was removed (access.revoked), or the club was deleted (club.deleted). A
// session revoked or the server stopping ends the stream without a word.
func (s *clubStream) ended(w StreamWriter) error {
	switch c := s.sub.Cause().(type) {
	case events.MembershipRevoked:
		data, err := json.Marshal(map[string]string{"reason": string(c.Reason)})
		if err != nil {
			return err
		}
		return w.Event(s.last, models.StreamAccessRevoked, data)
	case events.ClubDeleted:
		return w.Event(s.last, models.StreamClubDeleted, emptyJSON)
	}
	return nil
}

// deliver sends ev if it is the next one, catches up from the log if events
// came out of order, and drops copies of events already sent.
func (s *clubStream) deliver(ctx context.Context, w StreamWriter, ev events.ClubEvent) error {
	switch {
	case ev.Seq <= s.last:
		return nil
	case ev.Seq == s.last+1:
		if err := s.emit(w, ev.Seq, ev.Type, ev.Data); err != nil {
			return err
		}
		s.last = ev.Seq
		return nil
	default:
		return s.catchUp(ctx, w)
	}
}

// catchUp sends what the log has after last, or reset if that is too much.
func (s *clubStream) catchUp(ctx context.Context, w StreamWriter) error {
	missed, err := s.u.log.After(ctx, s.clubID, s.last, streamMaxReplay+1)
	if err != nil {
		return err
	}
	if len(missed) <= streamMaxReplay && (len(missed) == 0 || missed[0].Seq == s.last+1) {
		return s.send(w, missed)
	}
	current, err := s.u.log.LastSeq(ctx, s.clubID)
	if err != nil {
		return err
	}
	s.last = current
	return s.emit(w, s.last, StreamEventReset, emptyJSON)
}

func (s *clubStream) send(w StreamWriter, evs []models.ClubStreamEvent) error {
	for _, ev := range evs {
		if err := s.emit(w, ev.Seq, ev.Type, ev.Payload); err != nil {
			return err
		}
		s.last = ev.Seq
	}
	return nil
}

func (s *clubStream) stillAllowed(ctx context.Context) bool {
	p, err := s.u.sessions.Authenticate(ctx, s.token)
	if err != nil || p.MustChangePassword || p.UserID != s.userID {
		return false
	}
	ok, err := s.u.clubs.IsActiveMember(ctx, s.clubID, s.userID)
	return err == nil && ok
}
