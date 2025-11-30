package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/shared"
	"sport_platform/application/models/update_club_join_request"
	"sport_platform/application/validation"
	"sport_platform/internal/mapper"
	"sport_platform/internal/middleware"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
)

func UpdateJoinRequestStatusHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {
	claimsRaw, exists := ctx.Get(middleware.ClaimsKey)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"message": "Authorization required",
		})
		return
	}

	var request update_club_join_request.UpdateClubJoinRequestRequest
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

	authErr := checkUpdRights(userClaims)
	if authErr != nil {
		fmt.Println("User has no rights for this action")
		ctx.JSON(
			http.StatusForbidden,
			gin.H{
				"message": authErr.Error(),
			})
		return
	}

	fmt.Printf("Updating club join request with ID: %d\n", request.ID)
	var updateParams db_queries.UpdateClubJoinRequestStatusParams
	paramsMappingError := mapper.Mapper{}.Map(
		&updateParams,
		request,
	)
	if paramsMappingError != nil {
		fmt.Println(paramsMappingError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": fmt.Sprintf("Unknown error"),
		})
		return
	}

	doesClubJoinRequestExist, clubJoinRequestIsInternal := validation.ValidateClubJoinRequestExistsByID(ctx, wrapper, request)
	if !doesClubJoinRequestExist {
		if clubJoinRequestIsInternal {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": "Unknown error",
			})
		} else {
			ctx.JSON(http.StatusNotFound, gin.H{
				"message": "Club join request you are trying to update does not exist",
			})
		}
		return
	}

	updatedClub, updateError := wrapper.Db.Queries.UpdateClubJoinRequestStatus(ctx, updateParams)
	if updateError != nil {
		fmt.Printf("Update error: %v\n", updateError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to update club join request",
		})
		return
	}

	var response update_club_join_request.UpdateClubJoinRequestResponse

	mappingError := mapper.Mapper{}.Map(
		&response,
		updatedClub,
	)
	if mappingError != nil {
		fmt.Printf("Error happened while mapping a response: %s\n", mappingError)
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

func checkUpdRights(userClaims claims.UserClaims) error {
	if shared.UserRole(userClaims.Role) == shared.Admin || shared.UserRole(userClaims.Role) == shared.Teacher {
		return nil
	}
	return errors.New("You don't have permissions to update club join requests")
}
