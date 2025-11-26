package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/shared"
	"sport_platform/application/models/update_club"
	"sport_platform/application/validation"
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

	var request update_club.UpdateClubRequest
	if err := ctx.ShouldBindUri(&request); err != nil {
		fmt.Printf("ID parsing error: %s\n", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid club id",
		})
		return
	}
	userClaims := claimsRaw.(claims.UserClaims)

	if err := ctx.ShouldBindJSON(&request); err != nil {
		fmt.Printf("Parsing error: %s\n", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Something unusual happened",
		})
		return
	}

	club, getClubError := wrapper.Db.Queries.GetClubByID(ctx, request.ID)
	if getClubError != nil {
		switch {
		case errors.Is(getClubError, sql.ErrNoRows):
			fmt.Printf("Error happened while getting club: %s\n", getClubError)
			ctx.JSON(http.StatusNotFound, gin.H{
				"message": "No such club",
			})
			return

		default:
			fmt.Printf("Error happened while getting club: %s\n", getClubError)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": "Something unusual happened",
			})
			return
		}
	}

	authErr := checkUpdAuth(userClaims, club.TeacherID)
	if authErr != nil {
		fmt.Println("User has no rights for this action")
		ctx.JSON(
			http.StatusForbidden,
			gin.H{
				"message": authErr.Error(),
			})
		return
	}

	if request.TeacherID != nil {
		teacherIdOk, teacherIdIsInternal := validation.ValidateTeacherID(ctx, wrapper, request)
		if !teacherIdOk {
			if teacherIdIsInternal {
				ctx.JSON(http.StatusInternalServerError, gin.H{
					"message": "Unknown error",
				})
			} else {
				ctx.JSON(http.StatusBadRequest, gin.H{
					"message": "No such teacher ID",
				})
			}
			return
		}
	}
	if request.EducationLevelID != nil {
		educationLevelIdOk, educationLevelIdIsInternal := validation.ValidateEducationLevelID(ctx, wrapper, request)
		if !educationLevelIdOk {
			if educationLevelIdIsInternal {
				ctx.JSON(http.StatusInternalServerError, gin.H{
					"message": "Unknown error",
				})
			} else {
				ctx.JSON(http.StatusBadRequest, gin.H{
					"message": "No such education level ID",
				})
			}
			return
		}
	}
	if request.SportTypeID != nil {
		sportTypeIdOk, sportTypeIdIsInternal := validation.ValidateSportTypeID(ctx, wrapper, request)
		if !sportTypeIdOk {
			if sportTypeIdIsInternal {
				ctx.JSON(http.StatusInternalServerError, gin.H{
					"message": "Unknown error",
				})
			} else {
				ctx.JSON(http.StatusConflict, gin.H{
					"message": "No such sport type ID",
				})
			}
			return
		}
	}

	fmt.Printf("Updating club with ID: %d\n", request.ID)
	var updateParams db_queries.UpdateClubParams
	paramsMappingError := mapper.Mapper{}.Map(
		&updateParams,
		request,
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
		fmt.Printf("Update error: %v\n", updateError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to update club",
		})
		return
	}

	updatedClub, updatedClubError := wrapper.Db.Queries.GetClubByID(ctx, request.ID)
	if updatedClubError != nil {
		fmt.Printf("Error getting a response: %v\n", updatedClubError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to update club",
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

func checkUpdAuth(userClaims claims.UserClaims, teacherID int64) error {
	role := shared.UserRole(userClaims.Role)

	switch role {
	case shared.Admin:
		return nil
	case shared.Teacher:
		if userClaims.ID == teacherID {
			return nil
		}
		return errors.New("You can only update clubs you own")
	default:
		return errors.New("You don't have permissions to update this club")
	}
}
