package get_club

type GetClubRequest struct {
	ID int64 `json:"id" binding:"required"`
}

type GetClubsRequest struct {
	Limit          *int32  `json:"limit"`
	Offset         *int32  `json:"offset"`
	Name           *string `json:"name"`
	Place          *string `json:"place"`
	SportType      *string `json:"sport_type"`
	Teacher        *string `json:"teacher"`
	EducationLevel *string `json:"education_level"`
}
