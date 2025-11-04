package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"sport_platform/application/models/get_workout"
	"sport_platform/internal/mapper"
	"sport_platform/internal/service_wrapper"

	"github.com/gin-gonic/gin"
)

func GetWorkoutByIDHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {
	var request get_workout.GetWorkoutByIDRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		fmt.Printf("Parsing error: %s", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": fmt.Sprintf("can't parse query as error happened"),
		})
		return
	}

	workout, GetWorkoutError := wrapper.Db.Queries.GetWorkoutByID(ctx, request.ID)
	if GetWorkoutError != nil {
		fmt.Printf("Error happened while getting workout: %s\n", GetWorkoutError)
		switch {
		case errors.Is(GetWorkoutError, sql.ErrNoRows):
			ctx.JSON(
				http.StatusNotFound,
				gin.H{
					"message": "Workout not found",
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

	var response get_workout.GetWorkoutByIDResponse
	responseMappingError := mapper.Mapper{}.Map(
		&response,
		workout,
	)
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

	ctx.JSON(
		http.StatusOK,
		response,
	)
}
