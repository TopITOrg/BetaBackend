package handlers

import (
	"fmt"
	"net/http"
	"sport_platform/application/models/create_workout"
	"sport_platform/application/validation"
	"sport_platform/internal/mapper"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
)

func CreateWorkoutHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {
	var request create_workout.CreateWorkoutRequest
	if err := ctx.ShouldBind(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": fmt.Sprintf("cant parse query as error happend: %s", err),
		})
		return
	}

	var createParams db_queries.CreateWorkoutParams

	paramsMappingError := mapper.Mapper{}.Map(
		&createParams,
		request,
	)

	if paramsMappingError != nil {
		fmt.Println(paramsMappingError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}

	validateOk, validateErr := validation.ValidateCreateWorkout(ctx, wrapper, request)

	if validateErr != nil {
		fmt.Printf("Error while validating create workout: %s\n", validateErr)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Unknown error",
		})
		return
	}

	if !validateOk {
		fmt.Printf("Internal error while validating create workout\n")
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}

	workout, workoutCreationError := wrapper.Db.Queries.CreateWorkout(ctx, createParams)
	if workoutCreationError != nil {
		fmt.Printf("Error happened while creating workout: %s\n", workoutCreationError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}

	var response create_workout.CreateWorkoutResponse
	responseMappingError := mapper.Mapper{}.Map(
		&response,
		workout,
	)

	if responseMappingError != nil {
		fmt.Printf("Error happened while mapping a workout response: %s\n", responseMappingError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}
	ctx.JSON(
		http.StatusCreated,
		response,
	)
}
