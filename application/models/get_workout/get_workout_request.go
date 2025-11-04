package get_workout

type GetWorkoutByIDRequest struct {
	ID int64 `json:"id" binding:"required"`
}

type GetWorkoutsByClubRequest struct {
	ID     int64  `uri:"id" binding:"required"`
	Offset *int32 `form:"offset,omitempty"`
	Limit  *int32 `form:"limit,omitempty"`
}
