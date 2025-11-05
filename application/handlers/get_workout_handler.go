package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/get_workout"
	"sport_platform/application/validation"
	"sport_platform/internal/mapper"
	"sport_platform/internal/middleware"
	"sport_platform/internal/service_wrapper"

	"github.com/gin-gonic/gin"
)

func GetWorkoutByIDHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {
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

	userClaims, ok := claimsRaw.(claims.UserClaims)
	if !ok {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Invalid user claims",
		})
		return
	}

	var request get_workout.GetWorkoutByIDRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		fmt.Printf("Parsing error: %s", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "can't parse query as error happened",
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

	accessCheck, checkErr := validation.CheckWorkoutAccess(ctx, wrapper, userClaims, workout.ClubID)
	if checkErr != nil {
		fmt.Printf("Error checking workout access: %s\n", checkErr)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Error checking access rights",
		})
		return
	}

	if !accessCheck {
		ctx.JSON(http.StatusForbidden, gin.H{
			"message": "Access denied to this workout",
		})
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
