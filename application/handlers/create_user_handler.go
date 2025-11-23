package handlers

import (
	"fmt"
	"net/http"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/create_user"
	"sport_platform/application/models/shared"
	"sport_platform/application/validation"
	"sport_platform/internal/mapper"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
)

func CreateUserHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {
	var request create_user.CreateUserRequest
	if err := ctx.ShouldBind(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": fmt.Sprintf("can't parse query as error happened: %s\n", err),
		})
		return
	}

	var createParams db_queries.CreateUserParams

	paramsMappingError := mapper.Mapper{}.Map(
		&createParams,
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
		fmt.Printf("error happened while mapping params: %s\n", paramsMappingError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error1",
		})
		return
	}

	emailOk, emailIsInternal := validation.ValidateEmailUniqueness(ctx, wrapper, request)
	if !emailOk {
		if emailIsInternal {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": "Unknown error",
			})
			return
		} else {
			ctx.JSON(http.StatusConflict, gin.H{
				"message": "User with this email already exists",
			})
		}
	}
	phoneOk, phoneIsInternal := validation.ValidatePhoneNumberUniqueness(ctx, wrapper, request)
	if !phoneOk {
		if phoneIsInternal {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": "Unknown error",
			})
			return
		} else {
			ctx.JSON(http.StatusConflict, gin.H{
				"message": "User with this phone number already exists",
			})
		}
	}
	snlOk, snlIsInternal := validation.ValidateSocialNetworkUniqueness(ctx, wrapper, request)
	if !snlOk {
		if snlIsInternal {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": "Unknown error",
			})
			return
		} else {
			ctx.JSON(http.StatusConflict, gin.H{
				"message": "User with this social network link already exists",
			})
		}
	}

	user, userCreationError := wrapper.Db.Queries.CreateUser(ctx, createParams)

	if userCreationError != nil {
		fmt.Printf("error happened while creating user: %s\n", userCreationError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": fmt.Sprintf("can't create user: %s", userCreationError),
		})
		return
	}

	var userClaims claims.UserClaims

	claimsMappingError := mapper.Mapper{}.Map(&userClaims, user)
	if claimsMappingError != nil {
		fmt.Printf("error happened while mapping user claims: %s\n", claimsMappingError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error3",
		})
		return
	}

	accessToken, refreshToken, tokenGenerationError := wrapper.JwtHandler.GenerateJwtPair(userClaims, fmt.Sprintf("%d", user.ID))
	if tokenGenerationError != nil {
		fmt.Printf("error happened while generating JWT tokens %s\n", tokenGenerationError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error4",
		})
		return
	}

	var response create_user.CreateUserResponse

	responseMappingError := mapper.Mapper{}.Map(
		&response,
		user,
		struct {
			AccessToken  string
			RefreshToken string
		}{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
		},
	)

	if responseMappingError != nil {
		fmt.Printf("error happened while mapping a response: %s\n", responseMappingError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error5",
		})
		return
	}

	ctx.JSON(
		http.StatusCreated,
		response,
	)
}
