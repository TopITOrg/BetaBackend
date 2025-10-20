package get_club

type GetClubRequest struct {
	ID int64 `uri:"id" binding:"required"`
}

type GetClubsRequest struct {
	Limit *int32 `json:"limit"`
	Skip  int32  `json:"skip,default=0"`
}