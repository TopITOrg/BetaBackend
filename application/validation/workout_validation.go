package validation

//
//import (
//	"net/http"
//	"sport_platform/application/models/shared"
//	"sport_platform/application/models/update_workout"
//	"sport_platform/internal/service_wrapper"
//	"time"
//
//	"github.com/gin-gonic/gin"
//)
//
//func ValidateWorkoutUpdate(ctx *gin.Context, wrapper *service_wrapper.Wrapper, workoutID int64) bool {
//	userID, exists := ctx.Get("user_id")
//	if !exists {
//		ctx.JSON(http.StatusUnauthorized, gin.H{"message": "Unauthorized"})
//		return false
//	}
//
//	userRole, exists := ctx.Get("user_role")
//	if !exists {
//		ctx.JSON(http.StatusUnauthorized, gin.H{"message": "User role not found"})
//		return false
//	}
//
//	workout, err := wrapper.Db.Queries.GetWorkoutByID(ctx, workoutID)
//	if err != nil {
//		ctx.JSON(http.StatusNotFound, gin.H{"message": "Workout not found"})
//		return false
//	}
//
//	if userRole == string(shared.Admin) {
//		return true
//	}
//
//	club, err := wrapper.Db.Queries.GetClubByID(ctx, workout.ClubID)
//	if err != nil {
//		ctx.JSON(http.StatusNotFound, gin.H{"message": "Club not found"})
//		return false
//	}
//
//	if club.TeacherID != userID.(int64) {
//		ctx.JSON(http.StatusForbidden, gin.H{"message": "Only club teacher or admin can update workouts"})
//		return false
//	}
//
//	return true
//}
//
//func ValidateWorkoutUpdateData(request update_workout.UpdateWorkoutRequest) bool {
//	if request.StartDate != nil && request.EndDate != nil {
//		if request.StartDate.After(*request.EndDate) {
//			return false
//		}
//	}
//
//	if request.StartDate != nil && request.StartDate.Before(time.Now()) {
//		return false
//	}
//
//	return true
//}
