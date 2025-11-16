package handlers

import (
	"fmt"
	"net/http"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/create_club_join_request"
	"sport_platform/application/models/shared"
	"sport_platform/application/validation"
	"sport_platform/internal/mapper"
	"sport_platform/internal/middleware"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
)

func CreateClubJoinRequestHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {
	claimsRaw, exists := ctx.Get(middleware.ClaimsKey)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"message": "Authorization required",
		})
		return
	}
	userClaims := claimsRaw.(claims.UserClaims)

	var request create_club_join_request.CreateClubJoinRequestRequest
	if err := ctx.ShouldBind(&request); err != nil {
		fmt.Printf("Parsing error: %s\n", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Failed to parse club_id",
		})
		return
	}

	var createParams db_queries.CreateClubJoinRequestParams

	paramsMappingError := mapper.Mapper{}.Map(
		&createParams,
		request,
		struct {
			UserID int64
			Status shared.ClubJoinRequestStatus
		}{
			UserID: userClaims.ID,
			Status: shared.Submitted,
		},
	)

	if paramsMappingError != nil {
		fmt.Printf("error happened while mapping input: %s\n", paramsMappingError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}

	doesClubExist, clubIsInternal := validation.ValidateClubExistsByID(ctx, wrapper, request)
	if !doesClubExist {
		if clubIsInternal {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": "Unknown error",
			})
		} else {
			ctx.JSON(http.StatusNotFound, gin.H{
				"message": "Club you are trying to create join request for does not exist",
			})
		}
		return
	}

	doesClubJoinRequestExist, clubJoinRequestIsInternal := validation.ValidateClubJoinRequest(ctx, wrapper, struct {
		ClubID int64
		UserID int64
	}{
		ClubID: request.ClubID,
		UserID: userClaims.ID,
	})
	if !doesClubJoinRequestExist {
		if clubJoinRequestIsInternal {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": "Unknown error",
			})
		} else {
			ctx.JSON(http.StatusConflict, gin.H{
				"message": "Club join request you are trying to create already exists",
			})
		}
		return
	}

	clubJoinRequest, clubJoinRequestCreationError := wrapper.Db.Queries.CreateClubJoinRequest(ctx, createParams)

	if clubJoinRequestCreationError != nil {
		fmt.Printf("Error happened while creating club join request: %s\n", clubJoinRequestCreationError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}

	var response create_club_join_request.CreateClubJoinRequestResponse

	responseMappingError := mapper.Mapper{}.Map(
		&response,
		clubJoinRequest,
	)
	if responseMappingError != nil {
		fmt.Printf("Error happened while mapping a response: %s\n", responseMappingError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}

	ctx.JSON(
		http.StatusCreated,
		response,
	)
}
