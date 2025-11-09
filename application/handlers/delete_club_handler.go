package handlers

import (
	"fmt"
	"net/http"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/delete_club"
	"sport_platform/internal/middleware"
	"sport_platform/internal/service_wrapper"

	"github.com/gin-gonic/gin"
)

func DeleteClubHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {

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

	fmt.Printf("Deleting club with ID: %d\n", request.ClubID)

	deleteError := wrapper.Db.Queries.SDeleteClub(ctx, request.ClubID)
	if deleteError != nil {
		fmt.Printf("Delete error: %v\n", deleteError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete club",
		})
		return
	}

	response := delete_club.DeleteClubResponse{
		Message: "Successfully deleted a club",
		ID:      request.ClubID,
	}

	ctx.JSON(
		http.StatusOK,
		response,
	)
}
