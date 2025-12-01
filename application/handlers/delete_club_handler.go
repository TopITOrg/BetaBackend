package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/delete_club"
	"sport_platform/application/models/shared"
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
	if err := ctx.ShouldBindUri(&request); err != nil {
		fmt.Printf("Parsing error: %s\n", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "No such ID",
		})
		return
	}
	club, getClubError := wrapper.Db.Queries.GetClubByID(ctx, request.ClubID)
	if getClubError != nil {
		fmt.Printf("Error happened while getting club: %s\n", getClubError)
		switch {
		case errors.Is(getClubError, sql.ErrNoRows):
			ctx.JSON(
				http.StatusNotFound,
				gin.H{
					"message": "No such club",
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

	authErr := checkDelAuth(userClaims, club.TeacherID)
	if authErr != nil {
		fmt.Println("User has no rights for this action")
		ctx.JSON(
			http.StatusForbidden,
			gin.H{
				"message": authErr.Error(),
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

func checkDelAuth(userClaims claims.UserClaims, teacherID int64) error {
	role := shared.UserRole(userClaims.Role)

	switch role {
	case shared.Admin:
		return nil
	case shared.Teacher:
		if userClaims.ID == teacherID {
			return nil
		}
		return errors.New("You can only delete clubs you own")
	default:
		return errors.New("You don't have permissions to delete this club")
	}
}
