package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"sport_platform/application/models/get_workout"
	"sport_platform/internal/mapper"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
)

func GetWorkoutsByClubHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {
	var request get_workout.GetWorkoutsByClubRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		fmt.Printf("Parsing error: %s", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "can't parse request body",
		})
		return
	}

	params := db_queries.GetWorkoutsByClubIDParams{
		ClubID: &request.ClubID,
		Offset: request.Offset,
		Limit:  request.Limit,
	}

	workouts, err := wrapper.Db.Queries.GetWorkoutsByClubID(ctx, params)
	if err != nil {
		fmt.Printf("Error happened while getting workouts: %s\n", err)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			ctx.JSON(
				http.StatusNotFound,
				gin.H{
					"message": "Workouts not found",
				},
			)
		default:
			ctx.JSON(
				http.StatusInternalServerError,
				gin.H{
					"message": "Something unusual happened",
				},
			)
		}
		return
	}

	response := get_workout.GetWorkoutsByClubResponse{
		Workouts: make([]get_workout.GetWorkoutByIDResponse, 0),
	}

	for _, dbWorkout := range workouts {
		var workout get_workout.GetWorkoutByIDResponse
		responseMappingError := mapper.Mapper{}.Map(&workout, dbWorkout)
		if responseMappingError != nil {
			fmt.Printf("Error happened while forming a response: %s\n", responseMappingError)
			ctx.JSON(
				http.StatusInternalServerError,
				gin.H{
					"message": "Something unusual happened",
				},
			)
			return
		}
		response.Workouts = append(response.Workouts, workout)
	}

	ctx.JSON(http.StatusOK, response)
}
