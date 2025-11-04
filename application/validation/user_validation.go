package validation

import (
	"fmt"
	"net/http"
	"sport_platform/application/models/create_user"
	"sport_platform/internal/service_wrapper"

	"github.com/gin-gonic/gin"
)

func ValEmailUniqueness(ctx *gin.Context, wrapper *service_wrapper.Wrapper, request create_user.CreateUserRequest) bool {
	emailExists, emailExistenceError := wrapper.Db.Queries.CheckUExistByEmail(ctx, request.PhoneNumber)
	if emailExistenceError != nil {
		fmt.Printf("error happened while checking email uniqueness: %s\n", emailExistenceError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return false
	}
	if emailExists != 0 {
		ctx.JSON(http.StatusConflict, gin.H{
			"message": "User with this email already exists",
		})
		return false
	}
	return true
}

func ValPNUniqueness(ctx *gin.Context, wrapper *service_wrapper.Wrapper, request create_user.CreateUserRequest) bool {
	pnExists, pnExistenceError := wrapper.Db.Queries.CheckUExistByPhoneNum(ctx, request.PhoneNumber)
	if pnExistenceError != nil {
		fmt.Printf("error happened while checking phone number uniqueness: %s\n", pnExistenceError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return false
	}
	if pnExists != 0 {
		ctx.JSON(http.StatusConflict, gin.H{
			"message": "User with this phone number already exists",
		})
		return false
	}
	return true
}

func ValSnlUniqueness(ctx *gin.Context, wrapper *service_wrapper.Wrapper, request create_user.CreateUserRequest) bool {
	snlExists, snlExistenceError := wrapper.Db.Queries.CheckUExistBySNLink(ctx, request.SocialNetworkLink)
	if snlExistenceError != nil {
		fmt.Printf("error happened while checking snl uniqueness: %s\n", snlExistenceError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return false
	}
	if snlExists != 0 {
		ctx.JSON(http.StatusConflict, gin.H{
			"message": "User with this social network link already exists",
		})
		return false
	}
	return true
}

func ValidateUsers(ctx *gin.Context, wrapper *service_wrapper.Wrapper, request create_user.CreateUserRequest) bool {
	if !ValEmailUniqueness(ctx, wrapper, request) {
		return false
	}

	if !ValPNUniqueness(ctx, wrapper, request) {
		return false
	}

	if !ValSnlUniqueness(ctx, wrapper, request) {
		return false
	}

	return true
}
