package update_workout

import "time"

type UpdateWorkoutRequest struct {
	ID        int64      `json:"id" binding:"required"`
	StartDate *time.Time `json:"start_date,omitempty"`
	EndDate   *time.Time `json:"end_date,omitempty"`
	Cancelled *bool      `json:"cancelled"`
}
