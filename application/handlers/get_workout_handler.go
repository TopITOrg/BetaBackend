package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/get_workout"
	"sport_platform/internal/mapper"
	"sport_platform/internal/middleware"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
)

func CheckWorkoutAccess(ctx *gin.Context, wrapper *service_wrapper.Wrapper, userClaims claims.UserClaims, clubID int64) (bool, error) {
	if userClaims.Role == "admin" {
		return true, nil
	}

	isTeacher, CheckTeacherErr := wrapper.Db.Queries.CheckUserClubTrainer(ctx, db_queries.CheckUserClubTrainerParams{
		ID:        clubID,
		TeacherID: userClaims.ID,
	})
	if CheckTeacherErr != nil && !errors.Is(CheckTeacherErr, sql.ErrNoRows) {
		return false, fmt.Errorf("error checking trainer status: %w", CheckTeacherErr)
	}
	if isTeacher {
		return true, nil
	}

	isMember, checkMemberErr := wrapper.Db.Queries.CheckUserClubMember(ctx, db_queries.CheckUserClubMemberParams{
		ClubID: clubID,
		UserID: userClaims.ID,
	})
	if checkMemberErr != nil && !errors.Is(checkMemberErr, sql.ErrNoRows) {
		return false, fmt.Errorf("error checking member status: %w", checkMemberErr)
	}

	return isMember, nil
}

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

	accessCheck, err := CheckWorkoutAccess(ctx, wrapper, userClaims, workout.ClubID)
	if err != nil {
		fmt.Printf("Error checking workout access: %s\n", err)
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
