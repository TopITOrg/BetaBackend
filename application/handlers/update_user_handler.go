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
	if userClaims.Role == string(shared.Admin) {
		return nil
	}

	if userClaims.Role == shared.Student {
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

	currentUserClaims := userClaimsInterface.(claims.UserClaims)

	if err := CheckUpdateAuth(currentUserClaims, request.ID); err != nil {
		fmt.Printf("Erorr: %v", err)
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
		fmt.Printf("Mapping error: %v", paramsMappingError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}

	user, UpdateUserErr := wrapper.Db.Queries.UpdateUser(ctx, updateParams)
	if UpdateUserErr != nil {
		fmt.Printf("Cant't update user: %v", UpdateUserErr)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}

	var response update_user.UpdateUserResponse

	responseMappingError := mapper.Mapper{}.Map(&response, user)
	if responseMappingError != nil {
		fmt.Printf("Response mapping error: %v", responseMappingError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}

	ctx.JSON(http.StatusOK, response)
}
