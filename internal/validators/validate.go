package validators

import (
	"context"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"
)

type CustomValidators struct {
	wrapper *service_wrapper.Wrapper
}

func NewCustomValidators(wrapper *service_wrapper.Wrapper) *CustomValidators {
	return &CustomValidators{
		wrapper: wrapper,
	}
}

func (cv *CustomValidators) ClubExists(clubID int64) bool {
	if clubID <= 0 {
		return false
	}

	_, err := cv.wrapper.Db.Queries.GetClubByID(context.Background(), clubID)
	return err == nil
}

func (cv *CustomValidators) ClubOwnerOrAdmin(userID, clubID int64) bool {
	if userID <= 0 || clubID <= 0 {
		return false
	}

	canAccess, err := cv.wrapper.Db.Queries.CheckClubAccess(context.Background(), db_queries.CheckClubAccessParams{
		TeacherID: userID,
		ID:        clubID,
	})

	return err == nil && canAccess
}
