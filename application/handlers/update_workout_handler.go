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

	var updateParams *db_queries.UpdateWorkoutParams
	mapperMap := mapper.Mapper{}
	if err := mapperMap.Map(&updateParams, request); err != nil {
		fmt.Printf("Error mapping request to updateParams: %s\n", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Error processing request",
		})
		return
	}

	updatedWorkout, updatedWorkoutErr := wrapper.Db.Queries.UpdateWorkout(ctx, *updateParams)
	if updatedWorkoutErr != nil {
		fmt.Printf("Error updating workout: %s\n", updatedWorkoutErr)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to update workout",
		})
		return
	}

	var response update_workout.UpdateWorkoutResponse
	if err := mapperMap.Map(&response, updatedWorkout); err != nil {
		fmt.Printf("Error mapping updatedWorkout to response: %s\n", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Error processing request",
		})
		return
	}

	ctx.JSON(
		http.StatusOK,
		response,
	)
}
