package validation

import (
	"database/sql"
	"errors"
	"fmt"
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
			return false, fmt.Errorf("workout not found")
		}
		return false, fmt.Errorf("failed to get workout: %w", getWorkoutErr)
	}

	if userClaims.Role == shared.Admin {
		return true, nil
	}

	isTeacher, checkTeacherErr := wrapper.Db.Queries.CheckUserClubTrainer(ctx, db_queries.CheckUserClubTrainerParams{
		ID:        workout.ClubID,
		TeacherID: userClaims.ID,
	})
	if checkTeacherErr != nil && !errors.Is(checkTeacherErr, sql.ErrNoRows) {
		return false, fmt.Errorf("error checking trainer status: %w", checkTeacherErr)
	}

	return isTeacher, nil
}

func ValidateWorkoutUpdateData(request update_workout.UpdateWorkoutRequest) bool {
	if request.StartDate != nil && request.EndDate != nil {
		if request.StartDate.After(*request.EndDate) {
			return false
		}
	}

	if request.StartDate != nil && request.StartDate.Before(time.Now()) {
		return false
	}

	return true
}
