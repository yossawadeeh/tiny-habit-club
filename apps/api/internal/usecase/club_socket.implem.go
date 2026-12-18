package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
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
	// socketPingEvery: the server pings this often and checks the session
	// and membership again (plan approved 18 Dec 2026).
	socketPingEvery = 20 * time.Second
	// socketDeadAfter: a connection that has not answered for this long is
	// dropped, so presence turns offline within 30 s (RT-W7, F11 AC3). A ping
	// waits socketDeadAfter - pingEvery for its pong.
	socketDeadAfter = 30 * time.Second
	// socketWriteTimeout: a client that stops reading can't hold a write (and
	// the close that should follow) for ever.
	socketWriteTimeout = 10 * time.Second
	// socketCheckTimeout: a heartbeat's session and membership check on a slow
	// database gives up after this (close 1011), so it can't stall the loop
	// that also handles revocations.
	socketCheckTimeout = 5 * time.Second
	// socketSendTimeout bounds storing one chat message (the club's lock may
	// be busy); the client is told INTERNAL and can try again.
	socketSendTimeout = 10 * time.Second
	// chatResumeMax: more missed messages than this and the client reloads
	// the history instead (chat.resync), as the club's stream does past 100
	// events (US-9.1 AC5).
	chatResumeMax = 100
)

type socketClubs interface {
	MemberClubID(ctx context.Context, clubPublicID string, userID uint) (uint, error)
	IsActiveMember(ctx context.Context, clubID, userID uint) (bool, error)
}

// socketChat is what the socket needs of the chat (task 040).
type socketChat interface {
	Send(ctx context.Context, clubID, userID uint, clientMsgID, body string) (*ChatMessage, error)
	After(ctx context.Context, clubID uint, afterSeq int64, limit int) ([]ChatMessage, error)
	LastSeq(ctx context.Context, clubID uint) (int64, error)
}

type clubSocketUsecase struct {
	clubs        socketClubs
	chat         socketChat
	presence     repository.PresenceRepository
	loc          *time.Location
	hub          *events.ClubSocketHub
	sessions     SessionChecker
	logger       *zap.Logger
	pingEvery    time.Duration
	pongWait     time.Duration
	checkTimeout time.Duration
	newTicker    func(time.Duration) (<-chan time.Time, func())
	after        func(time.Duration) <-chan time.Time

	// Running sockets, so Shutdown can wait for their close frames. Add only
	// happens while not stopping, under mu, so it never races Wait.
	mu       sync.Mutex
	stopping bool
	running  sync.WaitGroup
	// Last seen writes in flight (task 042). Added only under the hub's lock
	// and never after its CloseAll, so Shutdown can wait for them.
	writes sync.WaitGroup
}

// NewClubSocketUsecase returns the ClubSocketUsecase. cfg.WSHeartbeat
// (default 20 s) is how often it pings; a connection silent for 1.5 times
// that (30 s) is dropped. It stores members' last seen as the hub reports it
// (task 042).
func NewClubSocketUsecase(cfg *config.Config, clubs repository.ClubRepository, chat ChatUsecase,
	presence repository.PresenceRepository, hub *events.ClubSocketHub, sessions SessionChecker,
	logger *zap.Logger) ClubSocketUsecase {
	every, dead := socketPingEvery, socketDeadAfter
	if cfg.WSHeartbeat > 0 {
		every, dead = cfg.WSHeartbeat, cfg.WSHeartbeat*3/2
	}
	u := &clubSocketUsecase{clubs: clubs, chat: chat, presence: presence, loc: cfg.Location, hub: hub,
		sessions: sessions, logger: logger, pingEvery: every, pongWait: dead - every,
		checkTimeout: socketCheckTimeout, newTicker: realTicker, after: time.After}
	hub.OnOffline(u.storeLastSeen)
	return u
}

func (u *clubSocketUsecase) Open(ctx context.Context, p utils.Principal, accessToken, clubPublicID string) (ClubSocket, error) {
	clubID, err := u.clubs.MemberClubID(ctx, clubPublicID, p.UserID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrClubNotFound
	}
	if err != nil {
		return nil, apperror.Internal(err)
	}
	s := &clubSocket{u: u, sub: u.hub.Subscribe(clubID, p.UserID, p.UserPublicID, p.SessionPublicID),
		clubID: clubID, userID: p.UserID, token: accessToken}
	// Check again now that it is subscribed: access that ended after the
	// check above was published before the subscription (as task 049 does).
	if ok, err := u.clubs.IsActiveMember(ctx, clubID, p.UserID); err != nil || !ok {
		if err != nil {
			s.Close()
			return nil, apperror.Internal(err)
		}
		s.sub.CloseGone() // not a member: no presence, no last seen
		return nil, ErrClubNotFound
	}
	return s, nil
}

func (u *clubSocketUsecase) Shutdown(ctx context.Context) {
	u.mu.Lock()
	u.stopping = true
	u.mu.Unlock()
	u.hub.CloseAll() // hands over the last seen of everyone still online
	done := make(chan struct{})
	go func() {
		u.running.Wait()
		u.writes.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
	}
}

// enter counts a running socket; false once Shutdown has begun.
func (u *clubSocketUsecase) enter() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.stopping {
		return false
	}
	u.running.Add(1)
	return true
}

type clubSocket struct {
	u      *clubSocketUsecase
	sub    *events.ClubSocketSubscription
	clubID uint
	userID uint
	token  string
	// Chat delivery, used by the loop only: nothing goes out before the
	// client's chat.resume; then every message after lastSent, in seq order.
	resumed  bool
	lastSent int64
	// Presence delivery (task 042), used by the loop only: nothing before the
	// client's presence.sync; then changes after the snapshot's version.
	presenceSynced  bool
	presenceVersion uint64
}

func (s *clubSocket) Close() { s.sub.Close() }

// ending is how the connection ends: a last message (only when access was
// lost), then a close frame, or a plain drop when the peer is gone.
type ending struct {
	last   *SocketMessage
	code   SocketCloseCode
	reason string
	drop   bool
	// silent: it stopped answering pings, so its member goes offline at once;
	// notMember: found not to be a member, so they leave the presence (042).
	silent    bool
	notMember bool
}

var (
	endDead     = ending{drop: true}
	endSilent   = ending{drop: true, silent: true}
	endStopping = ending{code: SocketCloseGoingAway, reason: "server stopping"}
)

func (s *clubSocket) Run(ctx context.Context, conn SocketConn) error {
	defer s.Close()
	if !s.u.enter() {
		return conn.Close(SocketCloseGoingAway, endStopping.reason)
	}
	defer s.u.running.Done()
	// Upgraded: only now is the member online (task 042), so the web
	// client's plain-GET probe (426) never shows them.
	s.sub.Present()

	// ctx is cancelled only after the close below: the library drops the
	// connection when a Read's context ends.
	ctx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	msgs := make(chan []byte)
	readErr := make(chan error, 1)
	beats := make(chan struct{})
	dead := make(chan struct{}, 1)
	wg.Add(2)
	go func() {
		defer wg.Done()
		s.read(ctx, conn, msgs, readErr)
	}()
	go func() {
		defer wg.Done()
		s.heartbeat(ctx, conn, beats, dead)
	}()

	end := s.loop(ctx, conn, msgs, readErr, beats, dead)
	switch { // how the member's presence takes it; the deferred Close keeps a grace
	case end.silent:
		s.sub.CloseDead()
	case end.notMember:
		s.sub.CloseGone()
	}
	err := s.finish(ctx, conn, end)
	cancel()
	wg.Wait()
	return err
}

func (s *clubSocket) loop(ctx context.Context, conn SocketConn, msgs <-chan []byte, readErr <-chan error,
	beats <-chan struct{}, dead <-chan struct{}) ending {
	for {
		// Lost access goes first: nothing more is answered after it.
		select {
		case <-s.sub.Closed():
			return s.lost()
		default:
		}
		select {
		case <-ctx.Done():
			return endStopping
		case <-s.sub.Closed():
			return s.lost()
		case <-readErr:
			return endDead // the client closed, or the connection broke
		case <-dead:
			return endSilent // no pong in time (RT-W7)
		case data := <-msgs:
			if err := s.answer(ctx, conn, data); err != nil {
				return s.failed(err)
			}
		case m := <-s.sub.Chat():
			if err := s.deliver(ctx, conn, m); err != nil {
				return s.failed(err)
			}
		case <-s.sub.ChatGap():
			if err := s.catchUp(ctx, conn); err != nil {
				return s.failed(err)
			}
		case c := <-s.sub.Presence():
			if err := s.presenceChanged(ctx, conn, c); err != nil {
				return s.failed(err)
			}
		case t := <-s.sub.Typing():
			if err := s.typingFrom(ctx, conn, t); err != nil {
				return s.failed(err)
			}
		case <-s.sub.PresenceGap():
			if err := s.presenceResync(ctx, conn); err != nil {
				return s.failed(err)
			}
		case <-beats:
			if end, ok := s.stillAllowed(ctx); !ok {
				return end
			}
		}
	}
}

// failed is how a failed write or chat read ends the connection.
func (s *clubSocket) failed(err error) ending {
	switch {
	case errors.Is(err, errSocketClosed):
		return s.lost()
	case errors.Is(err, errChatRead), errors.Is(err, errPresenceRead):
		return ending{code: SocketCloseInternal, reason: "try again"}
	case errors.Is(err, context.DeadlineExceeded):
		// The peer stopped reading for socketWriteTimeout: as good as a
		// silent connection, so no reconnect grace (042).
		return endSilent
	default:
		return endDead
	}
}

// read hands the client's messages to the loop until the connection fails.
func (s *clubSocket) read(ctx context.Context, conn SocketConn, msgs chan<- []byte, readErr chan<- error) {
	for {
		data, err := conn.Read(ctx)
		if err != nil {
			readErr <- err
			return
		}
		select {
		case msgs <- data:
		case <-ctx.Done():
			return
		}
	}
}

// heartbeat pings every pingEvery, tells the loop to check the session, and
// reports a ping that got no pong within pongWait (RT-W7). One ping at a time.
func (s *clubSocket) heartbeat(ctx context.Context, conn SocketConn, beats chan<- struct{}, dead chan<- struct{}) {
	tick, stop := s.u.newTicker(s.u.pingEvery)
	defer stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick:
		}
		select {
		case beats <- struct{}{}:
		case <-ctx.Done():
			return
		}
		pingCtx, cancelPing := context.WithCancel(ctx)
		pong := make(chan error, 1)
		go func() { pong <- conn.Ping(pingCtx) }()
		timeout := s.u.after(s.u.pongWait)
		var err error
		select {
		case err = <-pong:
		case <-timeout:
			err = errors.New("no pong")
			cancelPing()
			<-pong // the ping goroutine has returned
		}
		cancelPing()
		if err != nil {
			if ctx.Err() == nil {
				dead <- struct{}{}
			}
			return
		}
	}
}

// errSocketClosed: the subscription closed before a write.
var errSocketClosed = errors.New("socket closed")

// send writes m unless the subscription closed meanwhile.
func (s *clubSocket) send(ctx context.Context, conn SocketConn, m SocketMessage) error {
	select {
	case <-s.sub.Closed():
		return errSocketClosed
	default:
	}
	return s.write(ctx, conn, m)
}

func (s *clubSocket) write(ctx context.Context, conn SocketConn, m SocketMessage) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	wctx, cancel := context.WithTimeout(ctx, socketWriteTimeout)
	defer cancel()
	return conn.Write(wctx, data)
}

// answer handles one client message.
func (s *clubSocket) answer(ctx context.Context, conn SocketConn, data []byte) error {
	var m SocketMessage
	if err := json.Unmarshal(data, &m); err != nil || m.Type == "" {
		return s.send(ctx, conn, socketError(m.ID, "BAD_MESSAGE"))
	}
	switch m.Type {
	case SocketPing:
		return s.send(ctx, conn, SocketMessage{Type: SocketPong, ID: m.ID})
	case SocketChatSend:
		return s.chatSend(ctx, conn, m)
	case SocketChatResume:
		return s.chatResume(ctx, conn, m)
	case SocketChatTyping:
		return s.typing(ctx)
	case SocketPresenceSync:
		return s.presenceSync(ctx, conn)
	default:
		return s.send(ctx, conn, socketError(m.ID, "UNSUPPORTED_MESSAGE"))
	}
}

func socketError(id, code string) SocketMessage {
	payload, _ := json.Marshal(map[string]string{"code": code})
	return SocketMessage{Type: SocketError, ID: id, Payload: payload}
}

// lost is how a closed subscription ends the connection: a member who left
// or was removed is told access.revoked, a deleted club club.deleted (RT-W9);
// a revoked session closes for a refresh (E7), a stopping server goes away.
func (s *clubSocket) lost() ending {
	switch c := s.sub.Cause().(type) {
	case events.MembershipRevoked:
		payload, _ := json.Marshal(map[string]string{"reason": string(c.Reason)})
		return ending{last: &SocketMessage{Type: models.StreamAccessRevoked, Payload: payload},
			code: SocketCloseGone, reason: "access revoked"}
	case events.ClubDeleted:
		return ending{last: &SocketMessage{Type: models.StreamClubDeleted, Payload: json.RawMessage(emptyJSON)},
			code: SocketCloseGone, reason: "club deleted"}
	case events.SessionsRevoked:
		return ending{code: SocketCloseSession, reason: "session revoked"}
	default:
		return endStopping
	}
}

// stillAllowed checks the session and the membership again (every
// heartbeat): an admin reset from the CLI (task 043) runs in another process
// and can't publish SessionsRevoked, and the access token expires (RT-W10).
func (s *clubSocket) stillAllowed(ctx context.Context) (ending, bool) {
	ctx, cancel := context.WithTimeout(ctx, s.u.checkTimeout)
	defer cancel()
	p, err := s.u.sessions.Authenticate(ctx, s.token)
	if err != nil {
		if ae, ok := apperror.As(err); ok && ae.HTTPStatus == http.StatusUnauthorized {
			return ending{code: SocketCloseSession, reason: "session expired"}, false
		}
		s.u.logger.Error("socket session check failed", zap.Error(err))
		return ending{code: SocketCloseInternal, reason: "try again"}, false
	}
	if p.UserID != s.userID {
		return ending{code: SocketCloseSession, reason: "session expired"}, false
	}
	if p.MustChangePassword {
		return ending{code: SocketClosePasswordChange, reason: "password change required"}, false
	}
	ok, err := s.u.clubs.IsActiveMember(ctx, s.clubID, s.userID)
	if err != nil {
		s.u.logger.Error("socket membership check failed", zap.Error(err))
		return ending{code: SocketCloseInternal, reason: "try again"}, false
	}
	if !ok {
		return ending{code: SocketCloseGone, reason: "not a member", notMember: true}, false
	}
	return ending{}, true
}

// finish sends the last message, if any, and closes the connection.
func (s *clubSocket) finish(ctx context.Context, conn SocketConn, end ending) error {
	if end.drop {
		return conn.CloseNow()
	}
	if end.last != nil {
		if err := s.write(ctx, conn, *end.last); err != nil {
			_ = conn.CloseNow()
			return err
		}
	}
	return conn.Close(end.code, end.reason)
}
