package handlers

import (
	"fmt"
	"net/http"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/delete_club"
	"sport_platform/internal/mapper"
	"sport_platform/internal/middleware"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/validators"

	"github.com/gin-gonic/gin"
)

func DeleteClubHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper, validators *validators.CustomValidators) {

	claimsRaw, exists := ctx.Get(middleware.ClaimsKey)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"message": "Authorization required",
		})
		return
	}

	userClaims := claimsRaw.(claims.UserClaims)

	var request delete_club.DeleteClubRequest
	if err := ctx.ShouldBindQuery(&request); err != nil {
		fmt.Printf("Parsing error: %s\n", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "No such ID",
		})
		return
	}

	request.UserID = userClaims.ID

	if !validators.ClubExists(request.ClubID) {
		fmt.Printf("db error: Club with ID %d not found\n", request.ClubID)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Something unusual happened",
		})
		return
	}

	if !validators.ClubOwnerOrAdmin(userClaims.ID, request.ClubID) {
		ctx.JSON(http.StatusForbidden, gin.H{
			"message": "You don't have permission to delete this club",
		})
		return
	}

	fmt.Printf("Deleting club with ID: %d\n", request.ClubID)

	deleteError := wrapper.Db.Queries.SDeleteClub(ctx, request.ClubID)
	if deleteError != nil {
		fmt.Printf("Delete error: %v\n", deleteError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete club",
		})
		return
	}

	var response delete_club.DeleteClubResponse

	mappingError := mapper.Mapper{}.Map(
		&response,
		struct {
			Message string
			ID      int64
		}{
			Message: "Successfully deleted a club",
			ID:      request.ClubID,
		},
	)
	if mappingError != nil {
		fmt.Printf("Error happened while generating response: %s\n", mappingError)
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
