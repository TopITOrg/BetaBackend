package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"sport_platform/application/models/create_workout"
	// "sport_platform/application/validation"
	"sport_platform/internal/mapper"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
)

func AttendeesForApprovedMembers(ctx *gin.Context, wrapper *service_wrapper.Wrapper, workoutID int64, clubID int64) error {
	requests, err := wrapper.Db.Queries.ListApprovedClubJoinRequests(ctx, clubID)
	if err != nil {
		return fmt.Errorf("failed to get approved join requests: %w", err)
	}

	if len(requests) == 0 {
		fmt.Printf("No approved members found for club %d\n", clubID)
		return nil
	}

	for _, request := range requests {
		_, GetAttendeeErr := wrapper.Db.Queries.GetAttendeeByWorkoutAndRequest(ctx, db_queries.GetAttendeeByWorkoutAndRequestParams{
			WorkoutID: workoutID,
			RequestID: request.ID,
		})

		if GetAttendeeErr == nil {
			fmt.Printf("Attendee already exists for workout %d and request %d\n", workoutID, request.ID)
			continue
		}

		if !errors.Is(GetAttendeeErr, sql.ErrNoRows) {
			// Какая-то другая ошибка (не "не найдено")
			fmt.Printf("Error checking attendee existence for workout %d and request %d: %s\n", workoutID, request.ID, GetAttendeeErr)
			// Продолжаем для остальных участников
			continue
		}

		_, WorkoutAttendeeErr := wrapper.Db.Queries.CreateWorkoutAttendee(ctx, db_queries.CreateWorkoutAttendeeParams{
			WorkoutID: workoutID,
			RequestID: request.ID,
		})

		if WorkoutAttendeeErr != nil {
			fmt.Printf("Failed to create attendee for request %d: %s\n", request.ID, WorkoutAttendeeErr)
			continue
		}
	}

	return nil
}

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

	// if !validation.ValidateCreateWorkout(ctx, wrapper, request) {
	//	return
	//}

	workout, workoutCreationError := wrapper.Db.Queries.CreateWorkout(ctx, createParams)
	if workoutCreationError != nil {
		fmt.Printf("Error happened while creating workout: %s\n", workoutCreationError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}

	attendeesCreationError := AttendeesForApprovedMembers(ctx, wrapper, workout.ID, request.ClubID)
	if attendeesCreationError != nil {
		fmt.Printf("Error creating workout attendees: %s\n", attendeesCreationError)
	}

	var response create_workout.CreateWorkoutResponse
	responseMappingError := mapper.Mapper{}.Map(
		&response,
		workout,
	)

	if responseMappingError != nil {
		fmt.Printf("Error happened while creating workout: %s\n", responseMappingError)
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
