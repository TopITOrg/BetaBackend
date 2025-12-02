package create_workout

import "time"

type CreateWorkoutResponse struct {
	ID        int64      `json:"id"`
	ClubID    int64      `json:"club_id"`
	ClubName  string     `json:"club_name"`
	StartDate *time.Time `json:"start_date"`
	EndDate   *time.Time `json:"end_date"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}
