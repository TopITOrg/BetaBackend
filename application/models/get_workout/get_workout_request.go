package get_workout

import "time"

type GetWorkoutByIDRequest struct {
	ID int64 `json:"id" binding:"required"`
}

type GetWorkoutsByClubRequest struct {
	ClubID    int64      `json:"club_id" binding:"required"`
	Offset    *int32     `json:"offset,omitempty"`
	Limit     *int32     `json:"limit,omitempty"`
	DateFrom  *time.Time `json:"date_from,omitempty"`
	DateTo    *time.Time `json:"date_to,omitempty"`
	Cancelled *bool      `json:"cancelled,omitempty"`
}
