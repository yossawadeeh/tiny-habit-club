//go:build integration

package handler_test

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/infrastructure/database"
	"tiny-habit-club/api/infrastructure/token"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/handler"
	"tiny-habit-club/api/internal/repo"
	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/routers"
	"tiny-habit-club/api/shared/events"
	"tiny-habit-club/api/shared/middlewares"
	"tiny-habit-club/api/shared/utils"
	"tiny-habit-club/api/third-party/storage"
)

// testEventLog is a stream event log whose hub nobody listens to.
func testEventLog(db *repo.DB, users repository.UserRepository, clock utils.Clock) *usecase.ClubEventLog {
	return usecase.NewClubEventLog(db, repository.NewClubStreamEventRepository(db), users,
		events.NewClubStreamHub(events.NewSessionRevocations(), events.NewClubAccess()), clock)
}

type streamServer struct {
	srv   *httptest.Server
	db    *gorm.DB
	users repository.UserRepository
	// The club WebSocket (task 039) runs on the same server and buses.
	socketHub *events.ClubSocketHub
	sockets   usecase.ClubSocketUsecase
	chat      usecase.ChatUsecase // task 040
}

// newStreamServer is the full HTTP stack with the club stream. The server has
// a ReadTimeout like production's (shorter), to show a stream outlives it.
func newStreamServer(t *testing.T, heartbeat time.Duration) *streamServer {
	t.Helper()
	gin.SetMode(gin.TestMode)
	cfg, err := config.NewConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.SSEHeartbeat = heartbeat
	cfg.WSHeartbeat = heartbeat
	if err := database.Migrate(cfg, "up"); err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() }) // else every test leaks a pool
	st, err := storage.NewS3Storage(cfg)
	if err != nil {
		t.Fatal(err)
	}
	clock := utils.NewSystemClock()
	revocations := events.NewSessionRevocations()
	access := events.NewClubAccess()
	hub := events.NewClubStreamHub(revocations, access)
	users := repository.NewUserRepository(db)
	limits := repository.NewRateLimitRepository(db)
	clubs := repository.NewClubRepository(db)
	files := repository.NewFileRepository(db)
	streamLog := repository.NewClubStreamEventRepository(db)
	eventLog := usecase.NewClubEventLog(db, streamLog, users, hub, clock)
	auth, err := usecase.NewAuthUsecase(cfg, users, repository.NewSessionRepository(db), repository.NewLoginAttemptRepository(db), clock, revocations, token.NewTokenIssuer(cfg))
	if err != nil {
		t.Fatal(err)
	}
	profile := usecase.NewProfileUsecase(users, limits, st, clock, zap.NewNop())
	requireAuth := middlewares.NewRequireAuth(auth)
	r := engine.New()
	routers.RegisterAuthRoutes(r, handler.NewAuthHandler(auth, profile, cfg), requireAuth)
	progress := usecase.NewProgressUsecase(cfg, clubs, repository.NewProgressRepository(db), st, clock)
	routers.RegisterClubRoutes(r, handler.NewClubHandler(usecase.NewClubUsecase(cfg, clubs, limits, clock, eventLog, repository.NewActivityRepository(db)), progress), requireAuth, middlewares.NewOptionalAuth(auth))
	routers.RegisterProgressRoutes(r, handler.NewProgressHandler(progress), requireAuth)
	routers.RegisterCheckInRoutes(r, handler.NewCheckInHandler(usecase.NewCheckInUsecase(cfg, clubs, repository.NewCheckInRepository(db), repository.NewActivityRepository(db), files, st, clock, zap.NewNop(), eventLog)), requireAuth)
	routers.RegisterActivityRoutes(r, handler.NewActivityHandler(usecase.NewActivityUsecase(clubs,
		repository.NewActivityRepository(db), repository.NewReactionRepository(db), st)), requireAuth)
	routers.RegisterReactionRoutes(r, handler.NewReactionHandler(usecase.NewReactionUsecase(clubs,
		repository.NewCheckInRepository(db), repository.NewReactionRepository(db), repository.NewActivityRepository(db),
		eventLog, clock)), requireAuth)
	routers.RegisterClubStreamRoutes(r, handler.NewClubStreamHandler(usecase.NewClubStreamUsecase(cfg, clubs, streamLog, hub, auth, clock, zap.NewNop()), clock), requireAuth)
	routers.RegisterMembershipRoutes(r, handler.NewMembershipHandler(usecase.NewMembershipUsecase(cfg, clubs,
		repository.NewMembershipRepository(db), repository.NewActivityRepository(db), st, clock, zap.NewNop(), eventLog, access)), requireAuth)
	socketHub := events.NewClubSocketHub(revocations, access, clock)
	chat := usecase.NewChatUsecase(cfg, db, clubs, repository.NewChatRepository(db), users, socketHub, st, clock)
	routers.RegisterChatRoutes(r, handler.NewChatHandler(chat), requireAuth)
	sockets := usecase.NewClubSocketUsecase(cfg, clubs, chat, repository.NewPresenceRepository(db), socketHub, auth, zap.NewNop())
	routers.RegisterClubSocketRoutes(r, handler.NewClubSocketHandler(sockets, cfg), requireAuth)
	srv := httptest.NewUnstartedServer(r)
	srv.Config.ReadTimeout = 300 * time.Millisecond
	srv.Start()
	// Sockets are hijacked: the server's Close doesn't end them.
	t.Cleanup(func() {
		sockets.Shutdown(context.Background())
		srv.Close()
		// Each server has its own pool: left open, -count=3 runs out of
		// Postgres connections ("too many clients").
		_ = db.Close()
	})
	return &streamServer{srv: srv, db: db.Gorm(), users: users, socketHub: socketHub, sockets: sockets, chat: chat}
}

// signUpAs registers a user with a known email.
func signUpAs(t *testing.T, srv *httptest.Server, name string) (*http.Client, string) {
	t.Helper()
	email := "it-stream-" + utils.NewPublicID() + "@x.com"
	return loginClient(t, srv, "/api/auth/register",
		`{"email":"`+email+`","password":"password1","passwordConfirm":"password1","displayName":"`+name+`"}`), email
}

// loginClient is a new device (cookie jar) signed in through path.
func loginClient(t *testing.T, srv *httptest.Server, path, body string) *http.Client {
	t.Helper()
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar}
	res, err := c.Post(srv.URL+path, "application/json", strings.NewReader(body))
	if err != nil || res.StatusCode/100 != 2 {
		t.Fatalf("%s: %v %v", path, res.StatusCode, err)
	}
	res.Body.Close()
	return c
}

type sseEvent struct {
	ID, Type, Data string
}

type sseConn struct {
	status int
	body   string
	events chan sseEvent
	beats  chan struct{}
	ended  chan struct{}
	cancel context.CancelFunc
}

// openStream connects and parses the stream in the background.
func openStream(t *testing.T, c *http.Client, url, lastEventID string) *sseConn {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if lastEventID != "" {
		req.Header.Set("Last-Event-ID", lastEventID)
	}
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	conn := &sseConn{status: res.StatusCode, events: make(chan sseEvent, 256), beats: make(chan struct{}, 256),
		ended: make(chan struct{}), cancel: cancel}
	if res.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(res.Body)
		res.Body.Close()
		conn.body = string(b)
		close(conn.ended)
		return conn
	}
	if ct := res.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("Content-Type = %q", ct)
	}
	go func() {
		defer close(conn.ended)
		defer res.Body.Close()
		sc := bufio.NewScanner(res.Body)
		var ev sseEvent
		for sc.Scan() {
			line := sc.Text()
			switch {
			case line == "":
				if ev != (sseEvent{}) {
					conn.events <- ev
				}
				ev = sseEvent{}
			case strings.HasPrefix(line, ":"):
				conn.beats <- struct{}{}
			case strings.HasPrefix(line, "id: "):
				ev.ID = strings.TrimPrefix(line, "id: ")
			case strings.HasPrefix(line, "event: "):
				ev.Type = strings.TrimPrefix(line, "event: ")
			case strings.HasPrefix(line, "data: "):
				ev.Data += strings.TrimPrefix(line, "data: ")
			}
		}
	}()
	return conn
}

func (c *sseConn) next(t *testing.T) sseEvent {
	t.Helper()
	select {
	case ev := <-c.events:
		return ev
	case <-time.After(2 * time.Second): // US-9.1 AC3: within 2 seconds
		t.Fatal("no event within 2 seconds")
		return sseEvent{}
	}
}

func (c *sseConn) want(t *testing.T, id, typ string) sseEvent {
	t.Helper()
	ev := c.next(t)
	if ev.ID != id || ev.Type != typ {
		t.Fatalf("got %+v, want id %s %s", ev, id, typ)
	}
	return ev
}

func (c *sseConn) waitEnded(t *testing.T, within time.Duration) {
	t.Helper()
	select {
	case <-c.ended:
	case <-time.After(within):
		t.Fatalf("stream still open after %v", within)
	}
}

func (c *sseConn) stillOpen(t *testing.T) {
	t.Helper()
	select {
	case <-c.ended:
		t.Fatal("stream ended")
	default:
	}
}

// newStreamClub: an owner's club that a friend joined. Returns the club's API base URL.
func newStreamClub(t *testing.T, s *streamServer, owner, friend *http.Client) (base, name string) {
	t.Helper()
	name = "วิ่งเช้า " + utils.NewPublicID()[:6]
	var club struct {
		ID          string `json:"id"`
		InviteToken string `json:"inviteToken"`
	}
	if st, code := send(t, owner, http.MethodPost, s.srv.URL+"/api/clubs", "application/json",
		strings.NewReader(`{"name":"`+name+`","emoji":"🏃","goalType":"daily","goalTarget":1}`), &club); st != 201 {
		t.Fatalf("create club: %d %s", st, code)
	}
	t.Cleanup(func() { s.db.Exec("DELETE FROM clubs WHERE public_id = ?", club.ID) })
	if friend != nil {
		if st, code := send(t, friend, http.MethodPost, s.srv.URL+"/api/invites/"+club.InviteToken+"/join", "", nil, nil); st != 200 {
			t.Fatalf("join: %d %s", st, code)
		}
		// The join logged member.joined (task 022). Tests of other events count
		// from seq 0, so start the club's log over; the feed keeps the join item.
		// No stream may be open yet: it would have seen the old seq.
		if err := s.db.Exec("DELETE FROM club_stream_events WHERE club_id = (SELECT id FROM clubs WHERE public_id = ?)", club.ID).Error; err != nil {
			t.Fatal(err)
		}
		if err := s.db.Exec("UPDATE clubs SET event_seq = 0 WHERE public_id = ?", club.ID).Error; err != nil {
			t.Fatal(err)
		}
	}
	return s.srv.URL + "/api/clubs/" + club.ID, name
}

func checkIn(t *testing.T, c *http.Client, base, message string) string {
	t.Helper()
	var ci struct {
		ID string `json:"id"`
	}
	if st, code := send(t, c, http.MethodPost, base+"/check-ins", "application/json",
		strings.NewReader(`{"message":"`+message+`"}`), &ci); st != 201 {
		t.Fatalf("check-in: %d %s", st, code)
	}
	return ci.ID
}

func editCheckIn(t *testing.T, c *http.Client, base, id, message string) {
	t.Helper()
	if st, code := send(t, c, http.MethodPatch, base+"/check-ins/"+id, "application/json",
		strings.NewReader(`{"message":"`+message+`"}`), nil); st != 200 {
		t.Fatalf("edit: %d %s", st, code)
	}
}

func cancelCheckIn(t *testing.T, c *http.Client, base, id string) {
	t.Helper()
	if st, code := send(t, c, http.MethodDelete, base+"/check-ins/"+id, "", nil, nil); st != 200 {
		t.Fatalf("cancel: %d %s", st, code)
	}
}

// Connect → 5 events → disconnect → 5 more → reconnect with Last-Event-ID →
// the 5 missed, in order, no duplicates, then live events (US-9.1 AC5, RT-S3).
func TestStreamResumesWithoutMissingOrRepeatingUS91AC5(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, _ := signUpAs(t, s.srv, "บอส")
	base, _ := newStreamClub(t, s, owner, friend)

	first := openStream(t, friend, base+"/stream", "")
	first.want(t, "0", "ready")
	ownerCI := checkIn(t, owner, base, "วิ่งแล้ว")
	first.want(t, "1", "checkin.created")
	editCheckIn(t, owner, base, ownerCI, "วิ่ง 3 กม.")
	editCheckIn(t, owner, base, ownerCI, "วิ่ง 4 กม.")
	friendCI := checkIn(t, friend, base, "")
	editCheckIn(t, friend, base, friendCI, "ตามมาแล้ว")
	first.want(t, "2", "checkin.updated")
	first.want(t, "3", "checkin.updated")
	created := first.want(t, "4", "checkin.created")
	if !strings.Contains(created.Data, `"checkInId":"`+friendCI+`"`) {
		t.Fatalf("data = %s", created.Data)
	}
	first.want(t, "5", "checkin.updated")

	// The connection drops; 5 events happen meanwhile.
	time.Sleep(400 * time.Millisecond) // longer than the server's ReadTimeout
	first.stillOpen(t)
	first.close(t)
	editCheckIn(t, owner, base, ownerCI, "วิ่ง 5 กม.")
	editCheckIn(t, owner, base, ownerCI, "วิ่ง 6 กม.")
	editCheckIn(t, friend, base, friendCI, "เหนื่อย")
	editCheckIn(t, friend, base, friendCI, "แต่สนุก")
	cancelCheckIn(t, owner, base, ownerCI)

	again := openStream(t, friend, base+"/stream", "5")
	for _, want := range []struct{ id, typ string }{
		{"6", "checkin.updated"}, {"7", "checkin.updated"}, {"8", "checkin.updated"},
		{"9", "checkin.updated"}, {"10", "checkin.deleted"}, {"10", "ready"},
	} {
		again.want(t, want.id, want.typ)
	}
	cancelCheckIn(t, friend, base, friendCI)
	again.want(t, "11", "checkin.deleted")
	select {
	case ev := <-again.events:
		t.Fatalf("extra event %+v", ev)
	case <-time.After(100 * time.Millisecond):
	}

	// The same through ?lastEventId= (clients that can't set headers).
	q := openStream(t, friend, base+"/stream?lastEventId=10", "")
	q.want(t, "11", "checkin.deleted")
	q.want(t, "11", "ready")
}

// close drops the connection from the client side.
func (c *sseConn) close(t *testing.T) {
	t.Helper()
	c.cancel()
	c.waitEnded(t, time.Second)
}

func TestOnlyActiveMembersCanOpenTheStreamE12(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	outsider, _ := signUpAs(t, s.srv, "คนนอก")
	base, name := newStreamClub(t, s, owner, nil)

	out := openStream(t, outsider, base+"/stream", "")
	if out.status != http.StatusNotFound || !strings.Contains(out.body, "CLUB_NOT_FOUND") || strings.Contains(out.body, name) {
		t.Fatalf("outsider: %d %s", out.status, out.body)
	}
	missing := openStream(t, owner, s.srv.URL+"/api/clubs/no-such-club/stream", "")
	if missing.status != http.StatusNotFound || missing.body != out.body {
		t.Fatalf("missing club answers differently: %d %s vs %s", missing.status, missing.body, out.body)
	}
	guest := openStream(t, &http.Client{}, base+"/stream", "")
	if guest.status != http.StatusUnauthorized || strings.Contains(guest.body, name) {
		t.Fatalf("guest: %d %s", guest.status, guest.body)
	}
}

// Logout closes that session's streams (all its tabs) at once; another
// device's stream stays open (US-1.2 AC4, E17).
func TestLogoutClosesTheSessionsStreamsUS12AC4E17(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, email := signUpAs(t, s.srv, "มายด์")
	phone := loginClient(t, s.srv, "/api/auth/login", `{"email":"`+email+`","password":"password1"}`)
	base, _ := newStreamClub(t, s, owner, nil)

	tab1 := openStream(t, owner, base+"/stream", "")
	tab2 := openStream(t, owner, base+"/stream", "")
	other := openStream(t, phone, base+"/stream", "")
	for _, c := range []*sseConn{tab1, tab2, other} {
		c.want(t, "0", "ready")
	}
	checkIn(t, phone, base, "")
	for _, c := range []*sseConn{tab1, tab2, other} {
		c.want(t, "1", "checkin.created")
	}

	res, err := owner.Post(s.srv.URL+"/api/auth/logout", "application/json", nil)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("logout: %v %v", res.StatusCode, err)
	}
	res.Body.Close()
	tab1.waitEnded(t, 2*time.Second)
	tab2.waitEnded(t, 2*time.Second)
	other.stillOpen(t)
	if again := openStream(t, owner, base+"/stream", ""); again.status != http.StatusUnauthorized {
		t.Fatalf("stream after logout: %d", again.status)
	}
}

// The admin reset CLI (task 043) changes the database from another process:
// the stream sees it at its next heartbeat. Until then heartbeats keep the
// connection alive (RT-S6).
func TestAdminResetEndsTheStreamAtTheNextHeartbeatUS121(t *testing.T) {
	s := newStreamServer(t, 100*time.Millisecond)
	owner, email := signUpAs(t, s.srv, "มายด์")
	base, _ := newStreamClub(t, s, owner, nil)

	conn := openStream(t, owner, base+"/stream", "")
	conn.want(t, "0", "ready")
	for range 5 {
		select {
		case <-conn.beats:
		case <-time.After(time.Second):
			t.Fatal("no heartbeat")
		}
	}
	conn.stillOpen(t)

	if _, err := usecase.NewAdminUsecase(s.users, utils.NewSystemClock()).ResetPassword(context.Background(), email); err != nil {
		t.Fatal(err)
	}
	conn.waitEnded(t, time.Second)
}

// A user who must set a new password can't open a stream (US-12.1 AC4).
func TestMustChangePasswordCantOpenTheStream(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, email := signUpAs(t, s.srv, "มายด์")
	base, _ := newStreamClub(t, s, owner, nil)
	s.db.Model(&models.User{}).Where("email = ?", email).Update("must_change_password", true)
	conn := openStream(t, owner, base+"/stream", "")
	if conn.status != http.StatusForbidden || !strings.Contains(conn.body, "PASSWORD_CHANGE_REQUIRED") {
		t.Fatalf("got %d %s", conn.status, conn.body)
	}
}
