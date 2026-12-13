package requestForm

// RemoveMemberRequest documents DELETE /api/clubs/{clubId}/members/{userId}.
type RemoveMemberRequest struct {
	ClubID      string `path:"clubId"`
	UserID      string `path:"userId" description:"The member's public user id from the member list"`
	ResetInvite bool   `query:"resetInvite" description:"true also issues a new invite link in the same transaction, so the old link stops working (US-5.2 AC4). The app sends true by default ([C #38])."`
}
