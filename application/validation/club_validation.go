package validation

import (
	"fmt"
	"net/http"
	"sport_platform/application/models/create_club"
	"sport_platform/internal/service_wrapper"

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
