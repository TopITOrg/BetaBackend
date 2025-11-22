package validation

import (
	"errors"
	"fmt"
	"sport_platform/application/models/update_user"
	"fmt"
	"sport_platform/application/models/create_user"
	"sport_platform/internal/service_wrapper"

	"github.com/gin-gonic/gin"
)

func ValidateEmailUniqueness(ctx *gin.Context, wrapper *service_wrapper.Wrapper, request create_user.CreateUserRequest) (bool, bool) {
	emailExists, emailExistenceError := wrapper.Db.Queries.CheckUExistByEmail(ctx, request.Email)
	if emailExistenceError != nil {
		fmt.Printf("error happened while checking email uniqueness: %s\n", emailExistenceError)
		return false, true
	}
	if emailExists != 0 {
		return false, false
	}
	return true, false
}

func ValidatePhoneNumberUniqueness(ctx *gin.Context, wrapper *service_wrapper.Wrapper, request create_user.CreateUserRequest) (bool, bool) {
	pnExists, pnExistenceError := wrapper.Db.Queries.CheckUExistByPhoneNum(ctx, request.PhoneNumber)
	if pnExistenceError != nil {
		fmt.Printf("error happened while checking email uniqueness: %s\n", pnExistenceError)
		return false, true
	}
	if pnExists != 0 {
		return false, false
	}
	return true, false
}

func ValidateSocialNetworkUniqueness(ctx *gin.Context, wrapper *service_wrapper.Wrapper, request create_user.CreateUserRequest) (bool, bool) {
	snlExists, snlExistenceError := wrapper.Db.Queries.CheckUExistBySNLink(ctx, request.SocialNetworkLink)
	if snlExistenceError != nil {
		fmt.Printf("error happened while checking email uniqueness: %s\n", snlExistenceError)
		return false, true
	}
	if snlExists != 0 {
		return false, false
	}
	return true, false
}
