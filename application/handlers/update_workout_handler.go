package handlers

import (
	"fmt"
	"net/http"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/update_workout"
	"sport_platform/application/validation"
	"sport_platform/internal/mapper"
	"sport_platform/internal/middleware"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"
	"strconv"

	"github.com/gin-gonic/gin"
)

func UpdateWorkoutHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {
	claimsRaw, exists := ctx.Get(middleware.ClaimsKey)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"message": "Authorization required",
		})
		return
	}
	userClaims := claimsRaw.(claims.UserClaims)

	workoutID, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid workout ID",
		})
		return
	}

	var request update_workout.UpdateWorkoutRequest
	if err := ctx.ShouldBind(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": fmt.Sprintf("Failed to parse request body: %s", err),
		})
		return
	}

	if valid := validation.ValidateWorkoutUpdateData(request); !valid {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid workout data",
		})
		return
	}

	ctx.Set("user_id", userClaims.ID)

	if valid := validation.ValidateWorkoutUpdate(ctx, wrapper, workoutID); !valid {
		return
	}

	updateParams := &db_queries.UpdateWorkoutParams{
		ID:        workoutID,
		StartDate: request.StartDate,
		EndDate:   request.EndDate,
		Cancelled: request.Cancelled,
	}

	updatedWorkout, err := wrapper.Db.Queries.UpdateWorkout(ctx, updateParams)
	if err != nil {
		fmt.Printf("Error updating workout: %s\n", err)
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
