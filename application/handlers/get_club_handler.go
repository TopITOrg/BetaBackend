package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"sport_platform/application/models/get_club"
	"sport_platform/internal/mapper"
	"sport_platform/internal/service_wrapper"

	"github.com/gin-gonic/gin"
)

func GetClubHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {

	var request get_club.GetClubRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		fmt.Printf("Parsing error: %s", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": fmt.Sprintf("can't parse query as error happened"),
		})
		return
	}
	club, getClubError := wrapper.Db.Queries.GetClubByID(ctx, request.ID)
	if getClubError != nil {
		if errors.Is(getClubError, sql.ErrNoRows) {
			ctx.JSON(
				http.StatusNotFound,
				gin.H{
					"message": "Club not found",
				},
			)
			return
		}

		fmt.Printf("Error happened while getting club: %s\n", getClubError)
		ctx.JSON(
			http.StatusInternalServerError,
			gin.H{
				"message": "Something unusual happened",
			},
		)
		return
	}

	var response get_club.GetClubResponse

	responseMappingError := mapper.Mapper{}.Map(
		&response,
		club,
	)

	if responseMappingError != nil {
		fmt.Printf("Error happened while forming a response: %s\n", responseMappingError)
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

func GetClubsHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {

	var request get_club.GetClubsRequest
	if err := ctx.ShouldBindQuery(&request); err != nil {
		fmt.Printf("Parsing error: %s", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": fmt.Sprintf("can't parse query as error happened"),
		})
		return
	}
	clubs, getClubsError := wrapper.Db.Queries.GetClubs(ctx, request.Limit)
	if getClubsError != nil {
		fmt.Printf("Error happened while getting clubs: %s\n", getClubsError)
		ctx.JSON(
			http.StatusInternalServerError,
			gin.H{
				"message": "Something unusual happened",
			},
		)
		return
	}

	var response []get_club.GetClubResponse
	for _, dbClub := range clubs {
		var club get_club.GetClubResponse
		responseMappingError := mapper.Mapper{}.Map(&club, dbClub)
		if responseMappingError != nil {
			fmt.Printf("Error happened while forming a response: %s\n", responseMappingError)
			ctx.JSON(
				http.StatusInternalServerError,
				gin.H{
					"message": "Something unusual happened",
				},
			)
		}
		response = append(response, club)
	}

	ctx.JSON(
		http.StatusOK,
		response,
	)
}