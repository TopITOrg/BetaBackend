package delete_club

type DeleteClubRequest struct {
	ClubID int64 `form:"id" binding:"required" validate:"required"`
	UserID int64
}
