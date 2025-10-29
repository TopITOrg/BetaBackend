package handlers

import (
	"fmt"
	"net/http"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/create_user"
	"sport_platform/application/models/shared"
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
			"message": "Unknown error",
		})
		return
	}

	emailExists, emailExistenceError := wrapper.Db.Queries.CheckUExistByEmail(ctx, request.Email)
	if emailExistenceError != nil {
		fmt.Printf("error happened while checking email uniqueness: %s\n", emailExistenceError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}
	if emailExists != 0 {
		ctx.JSON(http.StatusConflict, gin.H{
			"message": "User with this email already exists",
		})
		return
	}

	pnExists, pnExistenceError := wrapper.Db.Queries.CheckUExistByPhoneNum(ctx, request.PhoneNumber)
	if pnExistenceError != nil {
		fmt.Printf("error happened while checking phone number uniqueness: %s\n", pnExistenceError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}
	if pnExists != 0 {
		ctx.JSON(http.StatusConflict, gin.H{
			"message": "User with this phone number already exists",
		})
		return
	}

	snlExists, snlExistenceError := wrapper.Db.Queries.CheckUExistBySNLink(ctx, request.SocialNetworkLink)
	if snlExistenceError != nil {
		fmt.Printf("error happened while checking snl uniqueness: %s\n", snlExistenceError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}
	if snlExists != 0 {
		ctx.JSON(http.StatusConflict, gin.H{
			"message": "User with this social network link already exists",
		})
		return
	}

	user, userCreationError := wrapper.Db.Queries.CreateUser(ctx, createParams)

	if userCreationError != nil {
		fmt.Printf("error happened while creating user: %s\n", userCreationError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}

	var userClaims claims.UserClaims

	claimsMappingError := mapper.Mapper{}.Map(&userClaims, user)
	if claimsMappingError != nil {
		fmt.Printf("error happened while mapping user claims: %s\n", claimsMappingError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}

	accessToken, refreshToken, tokenGenerationError := wrapper.JwtHandler.GenerateJwtPair(userClaims, fmt.Sprintf("%d", user.ID))
	if tokenGenerationError != nil {
		fmt.Printf("error happened while generating JWT tokens %s\n", tokenGenerationError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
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
			"message": "Unknown error",
		})
		return
	}

	ctx.JSON(
		http.StatusCreated,
		response,
	)
}
