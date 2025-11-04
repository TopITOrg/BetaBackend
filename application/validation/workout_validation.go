package validation

import (
	"net/http"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/create_workout"
	"sport_platform/application/models/shared"
	"sport_platform/internal/middleware"
	"sport_platform/internal/service_wrapper"
	"time"

	"github.com/gin-gonic/gin"
)

func ValidateCreateWorkout(ctx *gin.Context, wrapper *service_wrapper.Wrapper, request create_workout.CreateWorkoutRequest) bool {
	claimsRaw, exists := ctx.Get(middleware.ClaimsKey)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"message": "Unauthorized",
		})
		return false
	}
	userClaims := claimsRaw.(claims.UserClaims)

	club, err := wrapper.Db.Queries.GetClubByID(ctx, request.ClubID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"message": "Club not found"})
		return false
	}

	isAdmin := userClaims.Role == string(shared.Admin)
	isTeacherOfClub := userClaims.Role == shared.Teacher && userClaims.ID == club.TeacherID

	if !isAdmin && !isTeacherOfClub {
		ctx.JSON(http.StatusForbidden, gin.H{"message": "Only club teacher or admin can create workouts"})
		return false
	}

	if request.StartDate.After(request.EndDate) {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Start date must be before end date"})
		return false
	}

	if request.StartDate.Before(time.Now()) {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Cannot create workout in the past"})
		return false
	}

	return true
}
