package update_club_join_request

type UpdateClubJoinRequestRequest struct {
	ID     int64  `uri:"requestId"`
	Status string `json:"status"`
}
