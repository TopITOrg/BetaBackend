package update_club

type ClubUri struct {
	ID int64 `uri:"id" binding:"required"`
}

type UpdateClubRequest struct {
	Name                   *string `json:"name,omitempty"`
	Description            *string `json:"description,omitempty"`
	SportTypeID            *int64  `json:"sport_type_id,omitempty"`
	TeacherID              *int64  `json:"teacher_id,omitempty"`
	TotalPlaces            *int32  `json:"total_places,omitempty"`
	Place                  *string `json:"place,omitempty"`
	EducationLevelID       *int64  `json:"education_level_id,omitempty"`
	RequiredWorkoutPerWeek *int32  `json:"required_workout_per_week,omitempty"`
}
