package delete_club

type DeleteClubRequest struct {
	ID int64 `uri:"id" form:"id" binding:"required,min=1"`
}
