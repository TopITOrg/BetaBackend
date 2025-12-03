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

func CheckWorkoutUpdateAccess(ctx *gin.Context, wrapper *service_wrapper.Wrapper, userClaims claims.UserClaims, workoutID int64) (bool, *db_queries.GetWorkoutByIDRow, error) {
	workout, getWorkoutErr := wrapper.Db.Queries.GetWorkoutByID(ctx, workoutID)
	if getWorkoutErr != nil {
		if errors.Is(getWorkoutErr, sql.ErrNoRows) {
			return false, nil, errors.New("workout not found")
		}
		return false, nil, fmt.Errorf("failed to get workout: %w", getWorkoutErr)
	}

	if userClaims.Role == shared.Admin {
		return true, &workout, nil
	}

	isTeacher := workout.TeacherID == userClaims.ID

	return isTeacher, &workout, nil
}

func ValidateWorkoutUpdateData(request update_workout.UpdateWorkoutRequest, existingWorkout *db_queries.GetWorkoutByIDRow) (bool, error) {
	startDate := existingWorkout.StartDate
	if request.StartDate != nil {
		startDate = request.StartDate
	}

	endDate := existingWorkout.EndDate
	if request.EndDate != nil {
		endDate = request.EndDate
	}
	
	if startDate != nil && endDate != nil {
		if startDate.After(*endDate) {
			return false, errors.New("start date needs to be before end date")
		}
	}

	if request.StartDate != nil && request.StartDate.Before(time.Now()) {
		return false, errors.New("start date needs to be in the future")
	}

	return true, nil
}
