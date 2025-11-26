package validation

import (
	"fmt"
	"sport_platform/application/models/create_club_join_request"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
)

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
