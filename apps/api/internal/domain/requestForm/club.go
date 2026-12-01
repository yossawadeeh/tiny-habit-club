package requestForm

// CreateClubRequest is the body of POST /api/clubs.
type CreateClubRequest struct {
	Name        string `json:"name" example:"วิ่งเช้า 3 กม."`
	Description string `json:"description" example:"วิ่งรอบสวนก่อนไปทำงาน"`
	Emoji       string `json:"emoji" example:"🏃"`
	GoalType    string `json:"goalType" enums:"daily,weekly,monthly" example:"weekly"`
	GoalTarget  int    `json:"goalTarget" example:"3"`
}

// UpdateClubRequest is the body of PATCH /api/clubs/{clubId}.
type UpdateClubRequest struct {
	Name        string `json:"name" example:"วิ่งเย็น"`
	Description string `json:"description"`
	Emoji       string `json:"emoji" example:"🚴"`
}

// ChangeGoalRequest is the body of PUT /api/clubs/{clubId}/goal.
type ChangeGoalRequest struct {
	GoalType   string `json:"goalType" enums:"daily,weekly,monthly" example:"daily"`
	GoalTarget int    `json:"goalTarget" example:"1"`
}
