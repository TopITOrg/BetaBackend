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
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": fmt.Sprintf("can't parse query as error happend: %s", err),
		})
		return
	}

	var createParams db_queries.CreateClubParams

	paramsMappingError := mapper.Mapper{}.Map(
		&createParams,
		request,
	)

	if paramsMappingError != nil {
		fmt.Println(paramsMappingError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error1",
		})
		return
	}

	club, err := wrapper.Db.Queries.CreateClub(ctx, createParams)

	if err != nil {
		fmt.Println(err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error2",
		})
		return
	}

	clubResponse, err := wrapper.Db.Queries.ModifyClubForResponse(ctx, club.ID)
	if err != nil {
		fmt.Println(err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error3",
		})
	}

	var response create_club.CreateClubResponse

	responseMappingError := mapper.Mapper{}.Map(
		&response,
		clubResponse,
	)

	if responseMappingError != nil {
		fmt.Println(responseMappingError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error4",
		})
		return
	}

	ctx.JSON(
		http.StatusCreated,
		response,
	)
}
