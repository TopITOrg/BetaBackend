package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/shared"
	"sport_platform/application/models/update_user"
	"sport_platform/application/validation"
	"sport_platform/internal/mapper"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
)

func CheckUpdateAuth(userClaims claims.UserClaims, targetUserID int64) error {
	if userClaims.Role == shared.Admin {
		return nil
	}
	if userClaims.ID == targetUserID {
		return nil
	}

	return errors.New("you can update only your own user")
}

func UpdateUserHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {
	var request update_user.UpdateUserRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		fmt.Printf("Can't parse query: %v\n", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Can't parse query"})
		return
	}

	userClaimsInterface, _ := ctx.Get("userClaims")
	currentUserClaims, ok := userClaimsInterface.(claims.UserClaims)
	if !ok {
		fmt.Printf("User not authenticated: %v\n", ok)
		ctx.JSON(http.StatusUnauthorized, gin.H{"message": "User not authenticated"})
		return
	}

	if CheckAuthErr := CheckUpdateAuth(currentUserClaims, request.ID); CheckAuthErr != nil {
		fmt.Printf("Can't update user: %v\n", CheckAuthErr)
		ctx.JSON(http.StatusForbidden, gin.H{"message": CheckAuthErr.Error()})
		return
	}

	currentUser, UserByIErr := wrapper.Db.Queries.GetUserById(ctx, request.ID)
	if UserByIErr != nil {
		fmt.Printf("User not found: %v\n", UserByIErr)
		ctx.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
		return
	}

	password := currentUser.Password
	if request.Password != "" {
		password = wrapper.PasswordHandler.HashPassword(request.Password)
	}

	var updateParams db_queries.UpdateUserParams
	mapperInstance := mapper.Mapper{}

	if mapperInstanceErr := mapperInstance.Map(
		&updateParams,
		request,
		map[string]interface{}{
			"Password": password,
			"ID":       request.ID,
			"Role":     currentUser.Role,
		},
	); mapperInstanceErr != nil {
		fmt.Printf("Error happended while mapperInstance: %v\n", mapperInstanceErr)
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Unknown error"})
		return
	}

	emailOk, emailCheckError := validation.ValidateEmailUniqueness(ctx, wrapper, request)
	phoneOk, phoneCheckError := validation.ValidatePhoneNumberUniqueness(ctx, wrapper, request)
	snlOk, snlCheckError := validation.ValidateSocialNetworkUniqueness(ctx, wrapper, request)
	if emailCheckError != nil || phoneCheckError != nil || snlCheckError != nil {
		fmt.Printf("error happended while checkong data uniquencess\n")
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "error happended while checkong data uniquencess",
		})
	}
	if !(emailOk || phoneOk || snlOk) {
		fmt.Printf("You can't update this user\n")
		ctx.JSON(http.StatusForbidden, gin.H{
			"message": "You can't update this user",
		})
	}

	user, UpdateUserErr := wrapper.Db.Queries.UpdateUser(ctx, updateParams)
	if UpdateUserErr != nil {
		fmt.Printf("Error happended while UpdateUser: %v\n", UpdateUserErr)
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Unknown error"})
		return
	}

	var response update_user.UpdateUserResponse
	if err := mapperInstance.Map(&response, user); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Unknown error"})
		return
	}

	ctx.JSON(http.StatusOK, response)
}
