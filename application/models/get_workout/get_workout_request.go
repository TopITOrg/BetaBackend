package get_workout

import "time"

type GetWorkoutByIDRequest struct {
	ID int64 `json:"id" binding:"required"`
}

type GetWorkoutsByClubRequest struct {
	ClubID    int64      `form:"club_id" json:"club_id" binding:"-"`
	Offset    *int32     `form:"offset" json:"offset,omitempty"`
	Limit     *int32     `form:"limit" json:"limit,omitempty"`
	DateFrom  *time.Time `form:"date_from" json:"date_from,omitempty"`
	DateTo    *time.Time `form:"date_to" json:"date_to,omitempty"`
	Cancelled *bool      `form:"cancelled" json:"cancelled,omitempty"`
}
