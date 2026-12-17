package usecase_test

import (
	"context"
	"testing"
	"time"

	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/utils"
)

type progressEnv struct {
	uc       usecase.ProgressUsecase
	clubUC   usecase.ClubUsecase
	clubs    *fakeClubs
	checkIns *fakeCheckIns
	users    *fakeUsers
	clock    *utils.FixedClock
}

var bkk = time.FixedZone("ICT", 7*3600)

func bkkAt(day string, hhmm string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", day+" "+hhmm, bkk)
	if err != nil {
		panic(err)
	}
	return t
}

func bkkDate(day string) time.Time { return bkkAt(day, "00:00") }

// newProgressEnv: users 7 มายด์, 8 ต้น, 9 แฟน, 10 บีม, 11 กิ๊ฟ, 12 จูน. The
// clock is Wed 25 Nov 2026 09:00 Bangkok, so the week is Sun 22 – Sat 28.
func newProgressEnv(t *testing.T) *progressEnv {
	t.Helper()
	ce := newClubEnv(t)
	ce.clock.T = bkkAt("2026-11-25", "09:00")
	e := &progressEnv{clubUC: ce.uc, clubs: ce.clubs, checkIns: newFakeCheckIns(), users: newFakeUsers(), clock: ce.clock}
	for _, name := range []string{"x1", "x2", "x3", "x4", "x5", "x6", "มายด์", "ต้น", "แฟน", "บีม", "กิ๊ฟ", "จูน"} {
		u := &models.User{Email: name + "@x.com", DisplayName: name, PublicID: "01USER" + name}
		if err := e.users.Create(context.Background(), u); err != nil {
			t.Fatal(err)
		}
	}
	e.uc = usecase.NewProgressUsecase(testConfig(t), e.clubs,
		&fakeProgress{clubs: e.clubs, checkIns: e.checkIns, users: e.users}, newFakeStorage(), e.clock)
	return e
}

// weeklyClub: 3 per week since Sun 15 Nov, owned by 7, with members who all
// joined that day.
func (e *progressEnv) weeklyClub(t *testing.T, members ...uint) string {
	t.Helper()
	c, err := e.clubUC.Create(context.Background(), 7, validClub())
	if err != nil {
		t.Fatal(err)
	}
	e.moveStart(c.Club.ID, "2026-11-15")
	for _, m := range members {
		e.clubs.addMemberAt(c.Club.ID, m, bkkDate("2026-11-15"))
	}
	return c.Club.PublicID
}

func (e *progressEnv) moveStart(clubID uint, day string) {
	e.clubs.mu.Lock()
	defer e.clubs.mu.Unlock()
	e.clubs.clubs[clubID].StartDate = bkkDate(day)
	for _, g := range e.clubs.goals {
		if g.ClubID == clubID {
			g.EffectiveFrom = bkkDate(day)
		}
	}
	for _, m := range e.clubs.members {
		if m.ClubID == clubID {
			m.JoinedAt = bkkDate(day)
		}
	}
}

func (e *progressEnv) checkIn(clubPublicID string, userID uint, when time.Time) {
	e.clubs.mu.Lock()
	var clubID uint
	for _, c := range e.clubs.clubs {
		if c.PublicID == clubPublicID {
			clubID = c.ID
		}
	}
	e.clubs.mu.Unlock()
	e.checkIns.mu.Lock()
	defer e.checkIns.mu.Unlock()
	e.checkIns.nextID++
	e.checkIns.rows = append(e.checkIns.rows, &models.CheckIn{
		ID: e.checkIns.nextID, PublicID: "ci" + when.Format("0102150405"), ClubID: clubID, UserID: userID,
		CheckDate: utils.DateIn(when, bkk), CreatedAt: when,
	})
}

func names(ms []usecase.MemberProgress) []string {
	out := make([]string, len(ms))
	for i, m := range ms {
		out[i] = m.Member.DisplayName
	}
	return out
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestClubTodayCardAndGoalBox(t *testing.T) {
	e := newProgressEnv(t)
	club := e.weeklyClub(t, 8, 9, 10, 11, 12)
	// Last week (15–21): มายด์ met 3/3.
	for _, d := range []string{"2026-11-16", "2026-11-17", "2026-11-18"} {
		e.checkIn(club, 7, bkkAt(d, "07:00"))
	}
	e.checkIn(club, 7, bkkAt("2026-11-23", "07:00"))  // มายด์ 1/3
	e.checkIn(club, 8, bkkAt("2026-11-22", "07:00"))  // ต้น
	e.checkIn(club, 8, bkkAt("2026-11-23", "07:00"))  //
	e.checkIn(club, 8, bkkAt("2026-11-25", "06:31"))  // ต้น 3/3, today
	e.checkIn(club, 9, bkkAt("2026-11-24", "07:00"))  // แฟน
	e.checkIn(club, 9, bkkAt("2026-11-25", "06:58"))  // แฟน 2/3, today
	e.checkIn(club, 11, bkkAt("2026-11-24", "07:00")) // กิ๊ฟ 1/3
	// จูน checked in today, then left: not counted anywhere (BR-M6, US-5.1 AC5).
	e.checkIn(club, 12, bkkAt("2026-11-25", "06:00"))
	e.clubs.mu.Lock()
	left := bkkAt("2026-11-25", "08:00")
	for _, m := range e.clubs.members {
		if m.UserID == 12 {
			m.LeftAt = &left
		}
	}
	e.clubs.mu.Unlock()

	p, err := e.uc.ClubToday(context.Background(), 7, club)
	if err != nil {
		t.Fatal(err)
	}
	if p.DaysLeft != 4 || p.PeriodEnd.Format("2006-01-02") != "2026-11-28" {
		t.Errorf("daysLeft=%d end=%s, want 4 (Wed–Sat, [C #33]) and 2026-11-28", p.DaysLeft, p.PeriodEnd.Format("2006-01-02"))
	}
	if got := names(p.Members); !sameStrings(got, []string{"บีม", "กิ๊ฟ", "มายด์", "แฟน", "ต้น"}) {
		t.Errorf("rows = %v, want most missing first then by name ([C #33])", got)
	}
	if got := names(p.CheckedIn); !sameStrings(got, []string{"ต้น", "แฟน"}) {
		t.Errorf("checked in = %v, want in check-in order", got)
	}
	if got := names(p.NotCheckedIn); !sameStrings(got, []string{"กิ๊ฟ", "บีม", "มายด์"}) {
		t.Errorf("not checked in = %v, want by name", got)
	}
	if p.ReachedCount != 1 {
		t.Errorf("reached = %d, want 1", p.ReachedCount)
	}
	badges := map[string]utils.Badge{}
	streaks := map[string]int{}
	for _, m := range p.Members {
		badges[m.Member.DisplayName] = m.Progress.Badge
		streaks[m.Member.DisplayName] = m.Progress.Streak.Current
		if m.IsMe != (m.Member.UserID == 7) {
			t.Errorf("%s isMe=%v", m.Member.DisplayName, m.IsMe)
		}
	}
	want := map[string]utils.Badge{"ต้น": utils.BadgeReached, "บีม": utils.BadgeNotStarted, "มายด์": utils.BadgeNone, "แฟน": utils.BadgeNone}
	for n, b := range want {
		if badges[n] != b {
			t.Errorf("%s badge = %q, want %q", n, badges[n], b)
		}
	}
	if streaks["มายด์"] != 1 || streaks["ต้น"] != 1 || streaks["บีม"] != 0 {
		t.Errorf("streaks = %v, want มายด์ 1, ต้น 1 (this week reached), บีม 0", streaks)
	}
	if p.CheckedIn[0].TodayCheckIn == nil || p.CheckedIn[0].TodayCheckIn.CreatedAt.In(bkk).Format("15:04") != "06:31" {
		t.Errorf("ต้น's check-in today = %+v", p.CheckedIn[0].TodayCheckIn)
	}
}

func TestClubTodayAtRiskAndFailedBadgesFollowTheEngine(t *testing.T) {
	e := newProgressEnv(t)
	club := e.weeklyClub(t, 8, 9)
	e.clock.T = bkkAt("2026-11-27", "09:00") // Fri: 2 days left (Fri, Sat)
	e.checkIn(club, 8, bkkAt("2026-11-23", "07:00"))
	e.checkIn(club, 7, bkkAt("2026-11-23", "07:00"))
	e.checkIn(club, 7, bkkAt("2026-11-24", "07:00"))
	p, err := e.uc.ClubToday(context.Background(), 7, club)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]utils.Badge{}
	for _, m := range p.Members {
		got[m.Member.DisplayName] = m.Progress.Badge
	}
	// ต้น 1/3: 2 missing, 2 days → ⚠️ (BR-G4). แฟน 0/3: 3 missing, 2 days → ❌.
	if got["ต้น"] != utils.BadgeAtRisk || got["แฟน"] != utils.BadgeFailed || got["มายด์"] != utils.BadgeNone {
		t.Errorf("badges = %v", got)
	}
}

func TestClubTodayOnlyForActiveMembers(t *testing.T) {
	e := newProgressEnv(t)
	club := e.weeklyClub(t, 8)
	_, err := e.uc.ClubToday(context.Background(), 9, club)
	wantCode(t, err, "CLUB_NOT_FOUND")
}

func TestClubTodaySignsAvatars(t *testing.T) {
	e := newProgressEnv(t)
	club := e.weeklyClub(t, 8)
	key := "avatars/01USERต้น/a.jpg"
	e.users.byID[8].AvatarKey = &key
	p, err := e.uc.ClubToday(context.Background(), 7, club)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range p.Members {
		if (m.Member.UserID == 8) != (m.AvatarURL != nil) {
			t.Errorf("%s avatarURL = %v", m.Member.DisplayName, m.AvatarURL)
		}
	}
}

// US-3.3 AC3: at risk first, then not checked in today, then the rest.
func TestHomeSortsAtRiskThenNotCheckedIn(t *testing.T) {
	e := newProgressEnv(t)
	done := e.weeklyClub(t, 8) // created first; I check in today
	pending := e.weeklyClub(t) // weekly, not today, not at risk
	daily, err := e.clubUC.Create(context.Background(), 7, usecase.CreateClubInput{Name: "อ่านหนังสือ", Emoji: "📚", GoalType: "daily", GoalTarget: 1})
	if err != nil {
		t.Fatal(err)
	}
	e.checkIn(done, 7, bkkAt("2026-11-25", "07:00"))
	e.checkIn(done, 8, bkkAt("2026-11-25", "07:10"))

	home, err := e.uc.Home(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	var order []string
	for _, h := range home {
		order = append(order, h.Club.Club.PublicID)
	}
	if !sameStrings(order, []string{daily.Club.PublicID, pending, done}) {
		t.Fatalf("order = %v, want daily (⚠️ not checked in, [C #29]), pending, done", order)
	}
	last := home[2]
	if !last.Mine.CheckedInToday || last.Mine.Current == nil || last.Mine.Current.Count != 1 || last.CheckedInCount != 2 {
		t.Errorf("done club: mine=%+v checkedInCount=%d", last.Mine.Current, last.CheckedInCount)
	}
}

// US-6.1 AC3: today's check-in is "เกินเป้า" once the week's goal was already reached.
func TestClubTodayMarksTodaysCheckInOverGoal(t *testing.T) {
	e := newProgressEnv(t)
	club := e.weeklyClub(t, 8) // 3 per week, today is Wed 25 Nov
	for _, d := range []string{"2026-11-22", "2026-11-23", "2026-11-24", "2026-11-25"} {
		e.checkIn(club, 7, bkkAt(d, "07:00")) // 4th this week
	}
	for _, d := range []string{"2026-11-23", "2026-11-24", "2026-11-25"} {
		e.checkIn(club, 8, bkkAt(d, "08:00")) // exactly the 3rd
	}
	p, err := e.uc.ClubToday(context.Background(), 7, club)
	if err != nil {
		t.Fatal(err)
	}
	over := map[string]bool{}
	for _, m := range p.CheckedIn {
		over[m.Member.DisplayName] = m.TodayOverGoal
	}
	if len(over) != 2 || !over["มายด์"] || over["ต้น"] {
		t.Fatalf("over goal today = %v, want มายด์ only", over)
	}
}
