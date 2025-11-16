package get_workout

import "time"

type GetWorkoutByIDRequest struct {
	ID int64 `json:"id" binding:"required"`
}

type GetWorkoutsByUserRequest struct {
	UserID    int64      `json:"user_id" binding:"required"`
	Offset    *int32     `json:"offset,omitempty"`
	Limit     *int32     `json:"limit,omitempty"`
	DateFrom  *time.Time `json:"date_from,omitempty"`
	DateTo    *time.Time `json:"date_to,omitempty"`
	Cancelled *bool      `json:"cancelled,omitempty"`
}
