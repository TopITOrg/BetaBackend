package delete_workout

type DeleteWorkoutRequest struct {
	ID int64 `json:"id" binding:"required"`
}
