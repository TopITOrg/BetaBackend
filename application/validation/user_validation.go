package validation

import (
	"errors"
	"fmt"
	"sport_platform/application/models/update_user"
	"sport_platform/internal/service_wrapper"

	"github.com/gin-gonic/gin"
)

func ValidateEmailUniqueness(ctx *gin.Context, wrapper *service_wrapper.Wrapper, request update_user.UpdateUserRequest) (bool, error) {
	if request.Email == nil {
		return true, nil
	}

	emailExists, emailExistenceError := wrapper.Db.Queries.CheckUExistByEmail(ctx, *request.Email)
	if emailExistenceError != nil {
		return false, errors.New("error happened while checking email uniqueness")
	}
	if emailExists != 0 {
		return false, nil
	}
	return true, nil
}

func ValidatePhoneNumberUniqueness(ctx *gin.Context, wrapper *service_wrapper.Wrapper, request update_user.UpdateUserRequest) (bool, error) {
	if request.PhoneNumber == nil {
		return true, nil
	}

	pnExists, pnExistenceError := wrapper.Db.Queries.CheckUExistByPhoneNum(ctx, *request.PhoneNumber)
	if pnExistenceError != nil {
		return false, errors.New("error happened while checking phone number uniqueness")
	}
	if pnExists != 0 {
		return false, nil
	}
	return true, nil
}

func ValidateSocialNetworkUniqueness(ctx *gin.Context, wrapper *service_wrapper.Wrapper, request update_user.UpdateUserRequest) (bool, error) {
	if request.SocialNetworkLink == nil {
		return true, nil
	}

	snlExists, snlExistenceError := wrapper.Db.Queries.CheckUExistBySNLink(ctx, *request.SocialNetworkLink)
	if snlExistenceError != nil {
		fmt.Printf("error happened while checking snl uniqueness: %s\n", snlExistenceError)
		return false, nil
	}
	if snlExists != 0 {
		return false, nil
	}
	return true, nil
}
