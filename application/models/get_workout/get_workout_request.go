package get_workout

type GetWorkoutByIDRequest struct {
	ID int64 `json:"id" binding:"required"`
}

type GetWorkoutsByClubRequest struct {
	ClubID int64  `json:"club_id"`
	Offset *int32 `json:"offset,omitempty"`
	Limit  *int32 `json:"limit,omitempty"`
}
