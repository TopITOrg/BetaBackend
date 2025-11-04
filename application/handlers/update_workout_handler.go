package handlers

import (
	"fmt"
	"net/http"
	"sport_platform/application/models/update_workout"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
)

func UpdateWorkoutHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {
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

	updateParams := &db_queries.UpdateWorkoutParams{
		ID:        request.ID,
		StartDate: request.StartDate,
		EndDate:   request.EndDate,
		Cancelled: request.Cancelled,
	}

	updatedWorkout, updatedWorkoutErr := wrapper.Db.Queries.UpdateWorkout(ctx, *updateParams)
	if updatedWorkoutErr != nil {
		fmt.Printf("Error updating workout: %s\n", updatedWorkoutErr)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to update workout",
		})
		return
	}

	response := update_workout.UpdateWorkoutResponse{
		ID:        updatedWorkout.ID,
		ClubID:    updatedWorkout.ClubID,
		Cancelled: updatedWorkout.Cancelled,
		CreatedAt: updatedWorkout.CreatedAt,
		UpdatedAt: updatedWorkout.UpdatedAt,
	}

	if updatedWorkout.StartDate != nil {
		response.StartDate = *updatedWorkout.StartDate
	}
	if updatedWorkout.EndDate != nil {
		response.EndDate = *updatedWorkout.EndDate
	}

	ctx.JSON(
		http.StatusOK,
		response,
	)
}
