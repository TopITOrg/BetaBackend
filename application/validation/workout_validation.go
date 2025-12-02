package validation

import (
	"errors"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/create_workout"
	"sport_platform/application/models/shared"
	"sport_platform/internal/middleware"
	"sport_platform/internal/service_wrapper"
	"time"

	"github.com/gin-gonic/gin"
)

func ValidateCreateWorkout(ctx *gin.Context, wrapper *service_wrapper.Wrapper, request create_workout.CreateWorkoutRequest) (bool, error) {
	claimsRaw, exists := ctx.Get(middleware.ClaimsKey)
	if !exists {
		return false, errors.New("unauthorized")
	}
	userClaims := claimsRaw.(claims.UserClaims)

	club, err := wrapper.Db.Queries.GetClubByID(ctx, request.ClubID)
	if err != nil {
		return false, errors.New("club not found")
	}

	isAdmin := userClaims.Role == shared.Admin
	isTeacherOfClub := userClaims.Role == shared.Teacher && userClaims.ID == club.TeacherID

	if !isAdmin && !isTeacherOfClub {
		return false, errors.New("only club teacher or admin can create workouts")
	}

	if request.StartDate.After(*request.EndDate) {
		return false, errors.New("start date must be before end date")
	}

	if request.StartDate.Before(time.Now()) {
		return false, errors.New("cannot create workout in the past")
	}

	return true, nil
}
