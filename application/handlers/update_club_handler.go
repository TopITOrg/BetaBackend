package handlers

import (
	"fmt"
	"net/http"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/update_club"
	"sport_platform/internal/mapper"
	"sport_platform/internal/middleware"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
)

func UpdateClubHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {
	claimsRaw, exists := ctx.Get(middleware.ClaimsKey)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"message": "Authorization required",
		})
		return
	}

	var clubUri update_club.ClubUri
	if err := ctx.ShouldBindUri(&clubUri); err != nil {
		fmt.Printf("ID parsing error: %s\n", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid club id",
		})
		return
	}
	userClaims := claimsRaw.(claims.UserClaims)

	var request update_club.UpdateClubRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		fmt.Printf("Parsing error: %s\n", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Something unusual happened",
		})
		return
	}

	club, getClubError := wrapper.Db.Queries.GetClubByID(ctx, clubUri.ID)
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

	authErr := checkUpdAuth(userClaims, club)
	if authErr != nil {
		fmt.Println("User has no rights for this action")
		ctx.JSON(
			http.StatusForbidden,
			gin.H{
				"message": authErr.Message,
			})
		return
	}

	fmt.Printf("Updating club with ID: %d\n", clubUri.ID)
	var updateParams db_queries.UpdateClubParams
	paramsMappingError := mapper.Mapper{}.Map(
		&updateParams,
		request,
		struct {
			ID int64
		}{
			ID: clubUri.ID,
		},
	)
	if paramsMappingError != nil {
		fmt.Println(paramsMappingError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": fmt.Sprintf("Unknown error"),
		})
		return
	}
	updateError := wrapper.Db.Queries.UpdateClub(ctx, updateParams)
	if updateError != nil {
		fmt.Printf("Delete error: %v\n", updateError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete club",
		})
		return
	}

	updatedClub, updatedClubError := wrapper.Db.Queries.GetClubByID(ctx, clubUri.ID)
	if updatedClubError != nil {
		fmt.Printf("Error getting a response: %v\n", updatedClubError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete club",
		})
		return
	}
	var response update_club.UpdateClubResponse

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

type UpdError struct {
	Message string
}

func checkUpdAuth(userClaims claims.UserClaims, club db_queries.GetClubByIDRow) *UpdError {

	if userClaims.Role == "Admin" {
		return nil
	}

	if userClaims.Role == "Teacher" {
		if userClaims.ID == club.TeacherID {
			return nil
		}
		return &UpdError{
			Message: "You can only update clubs you own",
		}
	}

	return &UpdError{
		Message: "You don't have permissions to update this club",
	}
}
