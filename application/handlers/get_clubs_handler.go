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

	var response get_club.GetClubsResponse
	responseMappingError := mapper.Mapper{}.Map(&response, struct {
		Clubs []db_queries.GetClubsRow
	}{
		Clubs: clubs,
	})
	if responseMappingError != nil {
		fmt.Printf("Error happened while mapping a response: %s\n", responseMappingError)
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
