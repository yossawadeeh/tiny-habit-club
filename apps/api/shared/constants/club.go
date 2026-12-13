package constants

// ClubEmojis is the fixed set a club can use (US-3.1 AC4.1), with the activity
// name shown on hover. The first one is the default. Keep in sync with
// apps/web/src/features/clubs/utils/club-emojis.ts.
var ClubEmojis = []struct{ Emoji, Label string }{
	{"🌱", "ทั่วไป"}, {"🏃", "วิ่ง"}, {"🚶", "เดิน"}, {"🏋️", "ยิม"}, {"🚴", "ปั่นจักรยาน"},
	{"🏊", "ว่ายน้ำ"}, {"🧘", "นั่งสมาธิ"}, {"🤸", "ยืดเหยียด"}, {"📚", "อ่านหนังสือ"}, {"💧", "ดื่มน้ำ"},
	{"😴", "นอนให้พอ"}, {"🥗", "กินผัก"}, {"🍳", "ทำอาหาร"}, {"🗣️", "ฝึกภาษา"}, {"✍️", "เขียนบันทึก"},
	{"🎸", "เล่นดนตรี"}, {"🎨", "วาดรูป"}, {"💰", "เก็บเงิน"}, {"📵", "ลดเล่นมือถือ"}, {"🧹", "ทำความสะอาด"},
}

const (
	DefaultClubEmoji        = "🌱"
	ClubNameMaxChars        = 50
	ClubDescriptionMaxChars = 300
	MaxClubsPerUser         = 20 // BR-M3
	MaxMembersPerClub       = 30 // BR-M2
	MaxClubCreatesPerDay    = 10 // BR-L
)

// CheckInMessageMaxChars is the longest check-in message (US-6.1 AC1.1).
const CheckInMessageMaxChars = 500
