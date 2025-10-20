package handlers

import (
	"fmt"
	"net/http"
	"sport_platform/application/models/create_club"
	"sport_platform/internal/mapper"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
)

func CreateClubHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {
	var request create_club.CreateClubRequest
	if err := ctx.ShouldBind(&request); err != nil {
		fmt.Printf("Parsing error: %s", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Failed to parse request body",
		})
		return
	}

	var createParams db_queries.CreateClubParams

	paramsMappingError := mapper.Mapper{}.Map(
		&createParams,
		request,
	)

	if paramsMappingError != nil {
		fmt.Printf("error happened while mapping input: %s", paramsMappingError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}

	club, ClubCreationError := wrapper.Db.Queries.CreateClub(ctx, createParams)

	if ClubCreationError != nil {
		fmt.Printf("Error happened while creating club: %s", ClubCreationError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}

	var response create_club.CreateClubResponse

	responseMappingError := mapper.Mapper{}.Map(
		&response,
		club,
	)

	if responseMappingError != nil {
		fmt.Printf("Error happened while mapping a response: %s", responseMappingError)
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
