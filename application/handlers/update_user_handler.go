package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/shared"
	"sport_platform/application/models/update_user"
	"sport_platform/internal/mapper"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
)

func CheckUpdateAuth(userClaims claims.UserClaims, targetUserID int64) error {
	if userClaims.Role == "Admin" {
		return nil
	}

	if userClaims.Role == "User" {
		if userClaims.ID == targetUserID {
			return nil
		}
	}

	return errors.New("вы не можете изменить данные другого пользователя")
}

func UpdateUserHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {
	var request update_user.UpdateUserRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Can't parse query",
		})
		return
	}

	userClaimsInterface, exists := ctx.Get("userClaims")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"message": "User not authenticated",
		})
		return
	}

	currentUserClaims, ok := userClaimsInterface.(claims.UserClaims)
	if !ok {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Invalid user claims",
		})
		return
	}

	if err := CheckUpdateAuth(currentUserClaims, request.ID); err != nil {
		ctx.JSON(http.StatusForbidden, gin.H{
			"message": err.Error(),
		})
		return
	}

	var updateParams db_queries.UpdateUserParams

	paramsMappingError := mapper.Mapper{}.Map(
		&updateParams,
		request,
		struct {
			Password []byte
			Role     string
		}{
			Password: wrapper.PasswordHandler.HashPassword(request.Password),
			Role:     shared.Student,
		},
	)

	if paramsMappingError != nil {
		fmt.Println(paramsMappingError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}

	user, UpdateUserErr := wrapper.Db.Queries.UpdateUser(ctx, updateParams)
	if UpdateUserErr != nil {
		fmt.Println(UpdateUserErr)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}

	updatedGroupName, groupNameErr := wrapper.Db.Queries.GetGroupName(ctx, user.ID)
	if groupNameErr != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}

	var accessToken, refreshToken string
	var tokenGenerationError error

	if currentUserClaims.ID == request.ID {
		var updatedUserClaims claims.UserClaims
		claimsMappingError := mapper.Mapper{}.Map(&updatedUserClaims, user)
		if claimsMappingError != nil {
			fmt.Println(claimsMappingError)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": "Unknown error",
			})
			return
		}

		accessToken, refreshToken, tokenGenerationError = wrapper.JwtHandler.GenerateJwtPair(updatedUserClaims, fmt.Sprintf("%d", user.ID))
		if tokenGenerationError != nil {
			fmt.Println(tokenGenerationError) // Исправлено: было claimsMappingError
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": "Unknown error",
			})
			return
		}
	}

	var response update_user.UpdateUserResponse

	if currentUserClaims.ID == request.ID {
		responseMappingError := mapper.Mapper{}.Map(
			&response,
			user,
			struct {
				GroupName    string
				AccessToken  string
				RefreshToken string
			}{
				GroupName:    updatedGroupName,
				AccessToken:  accessToken,
				RefreshToken: refreshToken,
			},
		)
		if responseMappingError != nil {
			fmt.Println(responseMappingError)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": "Unknown error",
			})
			return
		}
	} else {
		responseMappingError := mapper.Mapper{}.Map(
			&response,
			user,
			struct {
				GroupName string
			}{
				GroupName: updatedGroupName,
			},
		)
		if responseMappingError != nil {
			fmt.Println(responseMappingError)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": "Unknown error",
			})
			return
		}
	}

	ctx.JSON(http.StatusOK, response)
}
