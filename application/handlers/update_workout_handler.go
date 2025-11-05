package handlers

import (
	"fmt"
	"net/http"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/update_workout"
	"sport_platform/application/validation"
	"sport_platform/internal/middleware"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
)

func UpdateWorkoutHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {
	claimsRaw, exists := ctx.Get(middleware.ClaimsKey)
	if !exists {
		ctx.JSON(
			http.StatusUnauthorized,
			gin.H{
				"message": "Unauthorized",
			},
		)
		return
	}

	userClaims := claimsRaw.(claims.UserClaims)

	var request update_workout.UpdateWorkoutRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": fmt.Sprintf("Failed to parse request body: %s", err),
		})
		return
	}

	hasAccess, checkAccessErr := validation.CheckWorkoutUpdateAccess(ctx, wrapper, userClaims, request.ID)
	if checkAccessErr != nil {
		if checkAccessErr.Error() == "workout not found" {
			ctx.JSON(http.StatusNotFound, gin.H{
				"message": "Workout not found",
			})
		} else {
			fmt.Printf("Error checking workout update access: %s\n", checkAccessErr)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": "Error checking access rights",
			})
		}
		return
	}

	if !hasAccess {
		ctx.JSON(http.StatusForbidden, gin.H{"message": "Access denied to update this workout"})
		return
	}

	if !validation.ValidateWorkoutUpdateData(request) {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Invalid workout data"})
		return
	}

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
