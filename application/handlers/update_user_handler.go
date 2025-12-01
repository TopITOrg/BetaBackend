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
	"sport_platform/internal/middleware"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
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
	if err := ctx.ShouldBind(&request); err != nil {
		fmt.Printf("Can't parse query: %v\n", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Can't parse query"})
		return
	}

	userClaimsInterface, _ := ctx.Get(middleware.ClaimsKey)
	currentUserClaims, ok := userClaimsInterface.(claims.UserClaims)
	if !ok {
		fmt.Printf("User not authenticated: %v\n", ok)
		ctx.JSON(http.StatusUnauthorized, gin.H{"message": "User not authenticated"})
		return
	}

	if checkAuthErr := CheckUpdateAuth(currentUserClaims, request.ID); checkAuthErr != nil {
		fmt.Printf("Can't update user: %v\n", checkAuthErr)
		ctx.JSON(http.StatusForbidden, gin.H{"message": checkAuthErr.Error()})
		return
	}

	currentUser, userByIDErr := wrapper.Db.Queries.GetUserById(ctx, request.ID)
	switch {
	case userByIDErr != nil:
		fmt.Printf("User not found: %v\n", userByIDErr)
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": userByIDErr.Error()})
		return
	case errors.Is(userByIDErr, pgx.ErrNoRows):
		fmt.Printf("Something went wrong: %v\n", userByIDErr)
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "User not found"})
		return
	}

	password := currentUser.Password
	if request.Password != nil {
		password = wrapper.PasswordHandler.HashPassword(*request.Password)
	}

	updateParams := db_queries.UpdateUserParams{
		ID:                request.ID,
		FullName:          request.FullName,
		SocialNetworkLink: request.SocialNetworkLink,
		PhoneNumber:       request.PhoneNumber,
		Email:             request.Email,
		BirthDate:         request.BirthDate,
		Role:              nil,
		Password:          &password,
		GroupID:           request.GroupID,
	}

	emailOk, emailCheckError := validation.ValidateEmailUniquenessForUpdate(ctx, wrapper, request)
	phoneOk, phoneCheckError := validation.ValidatePhoneNumberUniquenessForUpdate(ctx, wrapper, request)
	snlOk, snlCheckError := validation.ValidateSocialNetworkUniquenessForUpdate(ctx, wrapper, request)
	if emailCheckError != nil || phoneCheckError != nil || snlCheckError != nil {
		fmt.Printf("error happended while checking data uniquencess\n")
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "error happened while checking data uniqueness",
		})
		return
	}
	if !emailOk || !phoneOk || !snlOk {
		fmt.Printf("You can't update this user\n")
		ctx.JSON(http.StatusForbidden, gin.H{
			"message": "Invalid data passed",
		})
		return
	}

	user, updateUserErr := wrapper.Db.Queries.UpdateUser(ctx, updateParams)
	if updateUserErr != nil {
		fmt.Printf("Error happended while UpdateUser: %v\n", updateUserErr)
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Unknown error"})
		return
	}

	var response update_user.UpdateUserResponse
	mapperInstance := mapper.Mapper{}
	if err := mapperInstance.Map(&response, user); err != nil {
		fmt.Printf("Error happened while mapperInstance Map: %v\n", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Unknown error"})
		return
	}

	ctx.JSON(http.StatusOK, response)
}
