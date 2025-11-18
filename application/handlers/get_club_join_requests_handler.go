package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/get_club_join_requests"
	"sport_platform/application/models/shared"
	"sport_platform/internal/mapper"
	"sport_platform/internal/middleware"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
)

func GetClubJoinRequestsHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {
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

	var request get_club_join_request.GetClubJoinRequestRequest
	if err := ctx.ShouldBindUri(&request); err != nil {
		fmt.Printf("ID parsing error: %s\n", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid club join request id",
		})
		return
	}

	userClaims := claimsRaw.(claims.UserClaims)

	if err := ctx.ShouldBindJSON(&request); err != nil {
		fmt.Printf("Parsing error: %s\n", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Something unusual happened",
		})
		return
	}

	authErr := checkGetRights(userClaims)
	if authErr != nil {
		fmt.Println("User has no rights for this action")
		ctx.JSON(
			http.StatusForbidden,
			gin.H{
				"message": authErr.Error(),
			})
		return
	}

	var getParams db_queries.GetClubJoinRequestsParams
	paramsMappingError := mapper.Mapper{}.Map(
		&getParams,
		request,
	)
	if paramsMappingError != nil {
		fmt.Println(paramsMappingError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": fmt.Sprintf("Unknown error"),
		})
		return
	}

	receivedClubs, receivedError := wrapper.Db.Queries.GetClubJoinRequests(ctx, getParams)
	if receivedError != nil {
		fmt.Printf("Get error: %v\n", receivedError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to get club join requests",
		})
		return
	}

	var response get_club_join_request.GetClubJoinRequestsResponse
	responseMappingError := mapper.Mapper{}.Map(&response, struct {
		ClubJoinRequests []db_queries.GetClubJoinRequestsRow
	}{
		ClubJoinRequests: receivedClubs,
	})

	if responseMappingError != nil {
		fmt.Printf("Error happened while mapping a response: %s\n", responseMappingError)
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

func checkGetRights(userClaims claims.UserClaims) error {
	if shared.UserRole(userClaims.Role) == shared.Admin || shared.UserRole(userClaims.Role) == shared.Teacher {
		return nil
	}
	return errors.New("You don't have permissions to get club join requests")
}
