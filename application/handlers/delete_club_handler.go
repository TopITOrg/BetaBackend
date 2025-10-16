package handlers

import (
	"fmt"
	"net/http"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/delete_club"
	"sport_platform/internal/mapper"
	"sport_platform/internal/middleware"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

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

	club, getClubError := wrapper.Db.Queries.GetClubByID(ctx, request.ID)
	if getClubError != nil {
		fmt.Printf("Error happened while getting club: %s\n", getClubError)
		ctx.JSON(
			http.StatusInternalServerError,
			gin.H{
				"message": "Something unusual happened",
			},
		)
		return
	}

	authErr := checkDelAuth(userClaims, club)
	if authErr != nil {
		fmt.Println("User has no rights for the action")
		ctx.JSON(
			http.StatusForbidden,
			gin.H{
				"message": authErr.Message,
			})
		return
	}

	fmt.Printf("Deleting club with ID: %d\n", request.ID)

	deleteError := wrapper.Db.Queries.SDeleteClub(ctx, request.ID)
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
			ID:      request.ID,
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

type AuthError struct {
	Message string
}

func checkDelAuth(userClaims claims.UserClaims, club db_queries.GetClubByIDRow) *AuthError {

	if userClaims.Role == "Admin" {
		return nil
	}

	if userClaims.Role == "Teacher" {
		if userClaims.ID == club.TeacherID {
			return nil
		}
		return &AuthError{
			Message: "You can only delete clubs you own",
		}
	}

	return &AuthError{
		Message: "You don't have permissions to delete clubs",
	}
}
