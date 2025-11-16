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
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
)

func GetWorkoutsByUserHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {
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

	var request get_workout.GetWorkoutsByUserRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		fmt.Printf("Parsing error: %s", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "can't parse request body",
		})
		return
	}

	accessCheck, checkErr := validation.CheckUserWorkoutsAccess(ctx, wrapper, userClaims, request.UserID)
	if checkErr != nil {
		fmt.Printf("Error checking user workouts access: %s\n", checkErr)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Error checking access rights",
		})
		return
	}

	if !accessCheck {
		ctx.JSON(http.StatusForbidden, gin.H{
			"message": "Access denied to user workouts",
		})
		return
	}

	params := db_queries.GetWorkoutsByUserIDParams{
		UserID:      request.UserID,
		OffsetValue: request.Offset,
		LimitValue:  request.Limit,
		DateFrom:    request.DateFrom,
		DateTo:      request.DateTo,
		Cancelled:   request.Cancelled,
	}

	workouts, GetWorkoutsErr := wrapper.Db.Queries.GetWorkoutsByUserID(ctx, params)
	if GetWorkoutsErr != nil {
		fmt.Printf("Error happened while getting user workouts: %s\n", GetWorkoutsErr)
		switch {
		case errors.Is(GetWorkoutsErr, sql.ErrNoRows):
			ctx.JSON(
				http.StatusNotFound,
				gin.H{
					"message": "User workouts not found",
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

	response := get_workout.GetWorkoutsByUserResponse{}
	mapperMap := mapper.Mapper{}
	if err := mapperMap.Map(&response.Workouts, workouts); err != nil {
		fmt.Printf("Error happened while forming a response: %s\n", err)
		ctx.JSON(
			http.StatusInternalServerError,
			gin.H{
				"message": "Something unusual happened",
			},
		)
		return
	}

	ctx.JSON(http.StatusOK, response)
}
