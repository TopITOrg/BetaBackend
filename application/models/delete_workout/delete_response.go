package delete_workout

type DeleteWorkoutResponse struct {
	Message   string `json:"message"`
	WorkoutID int64  `json:"workout_id"`
}
