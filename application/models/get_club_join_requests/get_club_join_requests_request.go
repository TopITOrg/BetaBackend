package get_club_join_request

type GetClubJoinRequestRequest struct {
	ClubID   int64   `json:"club_id"`
	UserID   int64   `json:"user_id"`
	ID       int64   `json:"id"`
	Status   *string `json:"status"`
	ClubName *string `json:"club_name"`
	UserName *string `json:"user_name"`
	Limit    *int32  `json:"limit"`
	Offset   *int32  `json:"offset"`
}
