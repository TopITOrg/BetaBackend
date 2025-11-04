package handlers

import (
	"fmt"
	"net/http"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/update_workout"
	"sport_platform/internal/mapper"
	"sport_platform/internal/middleware"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
)

func UpdateWorkoutHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {
	claimsRaw, exists := ctx.Get(middleware.ClaimsKey)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"message": "Unauthorized",
		})
		return
	}
	userClaims, ok := claimsRaw.(claims.UserClaims)
	if !ok {
		fmt.Printf("Invalid claims type: %T\n", claimsRaw)
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"message": "Invalid token claims",
		})
		return
	}

	var request update_workout.UpdateWorkoutRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": fmt.Sprintf("Failed to parse request body: %s", err),
		})
		return
	}

	//if valid := validation.ValidateWorkoutUpdateData(request); !valid {
	//	ctx.JSON(http.StatusBadRequest, gin.H{
	//		"message": "Invalid workout data",
	//	})
	//	return
	//}

	ctx.Set("user_id", userClaims.ID)

	//if valid := validation.ValidateWorkoutUpdate(ctx, wrapper, workoutID); !valid {
	//	ctx.JSON(http.StatusBadRequest, gin.H{
	//		"message": "Can't validate workout's update",
	//	})
	//	return
	//}

	updateParams := &db_queries.UpdateWorkoutParams{
		ID:        request.ID,
		StartDate: request.StartDate,
		EndDate:   request.EndDate,
		Cancelled: request.Cancelled,
	}

	updatedWorkout, updatedWorkoutErr := wrapper.Db.Queries.UpdateWorkout(ctx, updateParams)
	if updatedWorkoutErr != nil {
		fmt.Printf("Error updating workout: %s\n", updatedWorkoutErr)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to update workout",
		})
		return
	}

	var response update_workout.UpdateWorkoutResponse

	responseMappingError := mapper.Mapper{}.Map(&response, updatedWorkout)
	if responseMappingError != nil {
		fmt.Printf("Error mapping response: %s\n", responseMappingError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}

	ctx.JSON(
		http.StatusOK,
		response,
	)
}
