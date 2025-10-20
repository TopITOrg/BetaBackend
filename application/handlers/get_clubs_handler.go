package handlers

import (
	"fmt"
	"net/http"
	"sport_platform/application/models/get_club"
	"sport_platform/internal/mapper"
	"sport_platform/internal/service_wrapper"

	"github.com/gin-gonic/gin"
)

func GetClubsHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {

	var request get_club.GetClubsRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		fmt.Printf("Parsing error: %s", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": fmt.Sprintf("can't parse query as error happened"),
		})
		return
	}

	limit := int32(100000)
	if request.Limit != nil && *request.Limit > 0 {
		limit = *request.Limit
		if limit > 1000 {
			limit = 1000
		}
	}

	offset := request.Skip * limit

	clubs, getClubsError := wrapper.Db.Queries.GetClubs(ctx, struct {
		Limit  int32
		Offset int32
	}{
		Limit:  limit,
		Offset: offset})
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
