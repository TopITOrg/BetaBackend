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

	hasAccess, existingWorkout, checkAccessErr := validation.CheckWorkoutUpdateAccess(ctx, wrapper, userClaims, request.ID)
	if checkAccessErr != nil {
		fmt.Printf("Error checking workout access: %s\n", checkAccessErr)
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"message": "Unknown error",
		})
		return
	}

	if !hasAccess {
		ctx.JSON(http.StatusForbidden, gin.H{"message": "Access denied to update this workout"})
		return
	}

	validateOk, validateErr := validation.ValidateWorkoutUpdateData(request, existingWorkout)
	if validateErr != nil {
		fmt.Printf("Error happended while validating workout update request: %s\n", validateErr)
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"message": "Unknown error",
		})
		return
	}

	if !validateOk {
		fmt.Printf("Wrong request to update workout: %s\n", validateErr)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Unknown error",
		})
		return
	}

	updateParams := db_queries.UpdateWorkoutParams{
		ID: request.ID,
	}

	if request.StartDate != nil {
		updateParams.StartDate = request.StartDate
	}
	if request.EndDate != nil {
		updateParams.EndDate = request.EndDate
	}
	if request.Cancelled != nil {
		updateParams.Cancelled = request.Cancelled
	}

	updatedWorkout, updatedWorkoutErr := wrapper.Db.Queries.UpdateWorkout(ctx, updateParams)
	if updatedWorkoutErr != nil {
		fmt.Printf("Error updating workout: %s\n", updatedWorkoutErr)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to update workout",
		})
		return
	}

	if updatedWorkout.StartDate == nil || updatedWorkout.EndDate == nil {
		fmt.Printf("Updated workout has nil dates: %v\n", updatedWorkout)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Updated workout has nil dates",
		})
		return
	}

	response := update_workout.UpdateWorkoutResponse{
		ID:        updatedWorkout.ID,
		ClubID:    updatedWorkout.ClubID,
		ClubName:  updatedWorkout.ClubName,
		StartDate: *updatedWorkout.StartDate,
		EndDate:   *updatedWorkout.EndDate,
		Cancelled: updatedWorkout.Cancelled,
		CreatedAt: updatedWorkout.CreatedAt,
		UpdatedAt: updatedWorkout.UpdatedAt,
	}

	ctx.JSON(
		http.StatusOK,
		response,
	)
}
