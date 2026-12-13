package requestForm

// RemoveMemberRequest documents DELETE /api/clubs/{clubId}/members/{userId}.
type RemoveMemberRequest struct {
	ClubID      string `path:"clubId"`
	UserID      string `path:"userId" description:"The member's id (id in the member list)"`
	ResetInvite bool   `query:"resetInvite" description:"true also issues a new invite link in the same transaction, so the old link stops working (US-5.2 AC4). The app sends true by default ([C #38])."`
}

// DeleteClubRequest is the body of DELETE /api/clubs/{clubId}.
type DeleteClubRequest struct {
	Name string `json:"name" example:"วิ่งเช้า 3 กม." description:"The club name typed to confirm; must match after trimming both ends ([C #39])"`
}
