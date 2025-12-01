package get_club

import (
	"time"
)

type GetClubResponse struct {
	ID                     int64     `json:"id"`
	Name                   string    `json:"name"`
	Description            string    `json:"description"`
	SportTypeID            int64     `json:"sport_type_id"`
	SportType              string    `json:"sport_type"`
	TeacherID              int64     `json:"teacher_id"`
	Teacher                string    `json:"teacher"`
	TotalPlaces            *int32    `json:"total_places"`
	TakenPlaces            int32     `json:"taken_places,omitempty"`
	Place                  string    `json:"place"`
	EducationLevelID       int64     `json:"education_level_id"`
	EducationLevel         string    `json:"education_level"`
	RequiredWorkoutPerWeek int32     `json:"required_workout_per_week"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`
}
