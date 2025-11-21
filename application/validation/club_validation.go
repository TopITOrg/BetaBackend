package validation

import (
	"fmt"
	"net/http"
	"sport_platform/application/models/create_club"
	"sport_platform/application/models/create_club_join_request"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
)

func ValidateClub(ctx *gin.Context, wrapper *service_wrapper.Wrapper, request create_club.CreateClubRequest) bool {
	nameExists, nameExistenceError := wrapper.Db.Queries.CheckExistsClName(ctx, request.Name)
	if nameExistenceError != nil {
		fmt.Printf("error happened while checking club name uniqueness: %s\n", nameExistenceError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return false
	}
	if nameExists != 0 {
		ctx.JSON(http.StatusConflict, gin.H{
			"message": "Club with this name already exists",
		})
		return false
	}
	return true
}

func ValidateClubExistsByID(ctx *gin.Context, wrapper *service_wrapper.Wrapper, request create_club_join_request.CreateClubJoinRequestRequest) (bool, bool) {
	nameExists, nameExistenceError := wrapper.Db.Queries.CheckExistsClID(ctx, request.ClubID)
	if nameExistenceError != nil {
		fmt.Printf("error happened while checking club existence: %s\n", nameExistenceError)
		return false, true
	}
	if nameExists != 1 {
		return false, false
	}
	return true, false
}

func ValidateClubJoinRequest(ctx *gin.Context, wrapper *service_wrapper.Wrapper, request db_queries.CheckExistsClubJoinRequestParams) (bool, bool) {
	nameExists, nameExistenceError := wrapper.Db.Queries.CheckExistsClubJoinRequest(ctx, request)
	if nameExistenceError != nil {
		fmt.Printf("error happened while checking if club join request exists: %s\n", nameExistenceError)
		return false, true
	}
	if nameExists != 0 {
		return false, false
	}
	return true, false
}
