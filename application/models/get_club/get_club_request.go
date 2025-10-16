package get_club

type GetClubRequest struct {
	ID int64 `form:"id" binding:"required"`
}
