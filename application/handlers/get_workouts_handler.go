package handlers

import (
	"fmt"
	"net/http"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/get_workout"
	"sport_platform/application/models/shared"
	"sport_platform/internal/mapper"
	"sport_platform/internal/middleware"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
)

func checkWorkoutAccess(ctx *gin.Context, wrapper *service_wrapper.Wrapper, userClaims claims.UserClaims, clubID int64) error {
	club, err := wrapper.Db.Queries.GetClubByID(ctx, clubID)
	if err != nil {
		return fmt.Errorf("club not found")
	}

	switch userClaims.Role {
	case string(shared.Admin):
		return nil
	case shared.Teacher:
		if userClaims.ID == club.TeacherID {
			return nil
		}
		return fmt.Errorf("you can only access workouts for your clubs")
	case shared.Student:
		isMember, err := wrapper.Db.Queries.CheckClubMembership(ctx, db_queries.CheckClubMembershipParams{
			ClubID: clubID,
			UserID: userClaims.ID,
		})
		if err != nil {
			return fmt.Errorf("failed to check club membership")
		}
		if isMember {
			return nil
		}
		return fmt.Errorf("you are not a member of this club")
	default:
		return fmt.Errorf("you don't have permissions to access these workouts")
	}
}

func GetWorkoutsByClub(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {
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

	var request get_workout.GetWorkoutsByClubRequest
	if err := ctx.ShouldBind(&request); err != nil {
		fmt.Printf("Parsing error: %s", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": fmt.Sprintf("can't parse query as error happened"),
		})
		return
	}

	if err := checkWorkoutAccess(ctx, wrapper, userClaims, request.ID); err != nil {
		fmt.Printf("Access denied: %s\n", err)
		ctx.JSON(http.StatusForbidden, gin.H{
			"message": err.Error(),
		})
		return
	}

	var dbParams db_queries.GetWorkoutsByClubIDParams
	paramsMappingError := mapper.Mapper{}.Map(&dbParams, request)
	if paramsMappingError != nil {
		fmt.Printf("Error happened while forming an SQL request: %s\n", paramsMappingError)
		ctx.JSON(
			http.StatusInternalServerError,
			gin.H{
				"message": "Something unusual happened",
			},
		)
		return
	}

	workouts, getWorkoutsError := wrapper.Db.Queries.GetWorkoutsByClubID(ctx, dbParams)
	if getWorkoutsError != nil {
		fmt.Printf("Error happened while getting workouts: %s\n", getWorkoutsError)
		ctx.JSON(
			http.StatusInternalServerError,
			gin.H{
				"message": "Something unusual happened",
			},
		)
		return
	}

	var response get_workout.GetWorkoutsByClubResponse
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

	ctx.JSON(
		http.StatusOK,
		response,
	)
}
