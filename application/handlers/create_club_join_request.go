package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/create_club_join_request"
	"sport_platform/application/models/shared"
	"sport_platform/internal/mapper"
	"sport_platform/internal/middleware"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
)

func CreateClubJoinRequestHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {
	claimsRaw, exists := ctx.Get(middleware.ClaimsKey)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"message": "Authorization required",
		})
		return
	}
	userClaims := claimsRaw.(claims.UserClaims)

	var request create_club_join_request.CreateClubJoinRequestRequest
	if err := ctx.ShouldBind(&request); err != nil {
		fmt.Printf("Parsing error: %s\n", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Failed to parse club_id",
		})
		return
	}

	var createParams db_queries.CreateClubJoinRequestParams

	paramsMappingError := mapper.Mapper{}.Map(
		&createParams,
		request,
		struct {
			UserID int64
			Status string
		}{
			UserID: userClaims.ID,
			Status: shared.Submitted,
		},
	)

	if paramsMappingError != nil {
		fmt.Printf("error happened while mapping input: %s\n", paramsMappingError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}

	clubJoinRequest, clubJoinRequestCreationError := wrapper.Db.Queries.CreateClubJoinRequest(ctx, createParams)

	if clubJoinRequestCreationError != nil {
		fmt.Printf("Error happened while creating club join request: %s\n", clubJoinRequestCreationError)
		if errors.Is(clubJoinRequestCreationError, sql.ErrNoRows) {
			ctx.JSON(
				http.StatusNotFound,
				gin.H{
					"message": "No club you're creating a join request for",
				},
			)
			return
		}
		var pgErr *pgconn.PgError
		if errors.As(clubJoinRequestCreationError, &pgErr) {
			if pgErr.Code == "23505" { //unique key violation check (мой комментарий!! не булльте за ИИ)
				ctx.JSON(
					http.StatusConflict,
					gin.H{
						"message": "You have already sent a join request to this club",
					},
				)
				return
			}
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}

	var response create_club_join_request.CreateClubJoinRequestResponse

	responseMappingError := mapper.Mapper{}.Map(
		&response,
		clubJoinRequest,
	)

	if responseMappingError != nil {
		fmt.Printf("Error happened while mapping a response: %s\n", responseMappingError)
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
