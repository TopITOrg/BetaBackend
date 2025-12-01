package get_workout

import "time"

type GetWorkoutByIDResponse struct {
	ID        int64      `json:"id"`
	ClubID    int64      `json:"club_id"`
	ClubName  string     `json:"club_name"`
	StartDate *time.Time `json:"start_date"`
	EndDate   *time.Time `json:"end_date"`
	Cancelled bool       `json:"cancelled"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type GetWorkoutsByClubResponse struct {
	Workouts []GetWorkoutByIDResponse `json:"workouts"`
}
