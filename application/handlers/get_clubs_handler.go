package handlers

import (
	"fmt"
	"net/http"
	"sport_platform/application/models/get_club"
	"sport_platform/internal/mapper"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
)

func GetClubsHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {

	var request get_club.GetClubsRequest
	if err := ctx.ShouldBind(&request); err != nil {
		fmt.Printf("Parsing error: %s", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": fmt.Sprintf("can't parse query as error happened"),
		})
		return
	}
	fmt.Printf("GetClubs request received: %#v\n", request)
	var dbRequest db_queries.GetClubsParams
	requestMappingError := mapper.Mapper{}.Map(&dbRequest, request)
	if requestMappingError != nil {
		fmt.Printf("Error happened while forming an SQL request: %s\n", requestMappingError)
		ctx.JSON(
			http.StatusInternalServerError,
			gin.H{
				"message": "Something unusual happened",
			},
		)
		return
	}
	clubs, getClubsError := wrapper.Db.Queries.GetClubs(ctx, dbRequest)
	fmt.Println(clubs)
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
