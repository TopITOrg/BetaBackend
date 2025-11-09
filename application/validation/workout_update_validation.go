package validation

import (
	"database/sql"
	"errors"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/shared"
	"sport_platform/application/models/update_workout"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"
	"time"

	"github.com/gin-gonic/gin"
)

func CheckWorkoutUpdateAccess(ctx *gin.Context, wrapper *service_wrapper.Wrapper, userClaims claims.UserClaims, workoutID int64) (bool, error) {
	workout, getWorkoutErr := wrapper.Db.Queries.GetWorkoutByID(ctx, workoutID)
	if getWorkoutErr != nil {
		if errors.Is(getWorkoutErr, sql.ErrNoRows) {
			return false, errors.New("workout not found")
		}
		return false, errors.New("failed to get workout")
	}

	if userClaims.Role == shared.Admin {
		return true, nil
	}

	isTeacher, checkTeacherErr := wrapper.Db.Queries.CheckUserClubTrainer(ctx, db_queries.CheckUserClubTrainerParams{
		ID:        workout.ClubID,
		TeacherID: userClaims.ID,
	})
	if checkTeacherErr != nil && !errors.Is(checkTeacherErr, sql.ErrNoRows) {
		return false, errors.New("error checking teacher status")
	}

	return isTeacher, nil
}

func ValidateWorkoutUpdateData(request update_workout.UpdateWorkoutRequest) (bool, error) {
	if request.StartDate != nil && request.EndDate != nil {
		if request.StartDate.After(*request.EndDate) {
			return false, errors.New("start date needs to be before end date")
		}
	}

	if request.StartDate != nil && request.StartDate.Before(time.Now()) {
		return false, errors.New("start date needs to be in the future")
	}

	return true, nil
}
