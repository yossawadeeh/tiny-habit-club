package models

import "time"

// Club mirrors table clubs. 1 Club = 1 Habit (BR-M1).
type Club struct {
	ID          uint   `gorm:"primaryKey"`
	PublicID    string `gorm:"uniqueIndex;size:26"`
	Name        string
	Description *string
	Emoji       string
	OwnerID     uint
	InviteToken string
	StartDate   time.Time `gorm:"type:date"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Club member roles.
const (
	RoleOwner  = "owner"
	RoleMember = "member"
)

// ClubMember mirrors table club_members: one row per join.
type ClubMember struct {
	ID       uint `gorm:"primaryKey"`
	ClubID   uint
	UserID   uint
	Role     string
	JoinedAt time.Time
	LeftAt   *time.Time
	// LastSeenAt: when the member's last connection to the club page closed
	// (task 042, RT-W13); nil = not seen yet.
	LastSeenAt *time.Time
}

// Goal types (BR-G1).
const (
	GoalDaily   = "daily"
	GoalWeekly  = "weekly"
	GoalMonthly = "monthly"
)

// ClubGoal mirrors table club_goals: goal history of a club.
type ClubGoal struct {
	ID            uint `gorm:"primaryKey"`
	ClubID        uint
	GoalType      string
	Target        int
	EffectiveFrom time.Time `gorm:"type:date"`
	CreatedAt     time.Time
}
