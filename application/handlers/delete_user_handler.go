package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/delete_user"
	"sport_platform/application/models/shared"
	"sport_platform/internal/service_wrapper"

	"github.com/gin-gonic/gin"
)

func CheckDeleteAuth(userClaims claims.UserClaims, targetUserID int64) error {
	if userClaims.Role == string(shared.Admin) {
		return nil
	}

	if userClaims.Role == shared.Student || userClaims.Role == shared.Teacher {
		if userClaims.ID == targetUserID {
			return nil
		}
	}

	return errors.New("вы не можете удалить другого пользователя")
}

func DeleteUserHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {
	var request delete_user.DeleteUserRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("%v", err),
		})
		return
	}

	userID := request.ID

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

	if err := CheckDeleteAuth(currentUserClaims, userID); err != nil {
		ctx.JSON(http.StatusForbidden, gin.H{
			"message": err.Error(),
		})
		return
	}

	_, GetUserError := wrapper.Db.Queries.GetUserById(ctx, userID)
	if GetUserError != nil {
		fmt.Println(GetUserError)
		ctx.JSON(http.StatusNotFound, gin.H{
			"message": "User not found",
		})
		return
	}

	if currentUserClaims.Role == "User" && currentUserClaims.ID == userID {
		currentUser, GetUserError := wrapper.Db.Queries.GetUserById(ctx, userID)
		if GetUserError != nil {
			fmt.Println(GetUserError)
			ctx.JSON(http.StatusNotFound, gin.H{
				"message": "User not found",
			})
			return
		}

		isValid, VerifyPasswordError := wrapper.PasswordHandler.VerifyPassword(request.Password, currentUser.Password)
		if VerifyPasswordError != nil {
			fmt.Println(VerifyPasswordError)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": "Error verifying password",
			})
			return
		}

		if !isValid {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"message": "Invalid password",
			})
			return
		}
	}

	DeleteUserError := wrapper.Db.Queries.DeleteUser(ctx, userID)
	if DeleteUserError != nil {
		fmt.Println(DeleteUserError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return
	}

	ctx.JSON(http.StatusOK, delete_user.DeleteUserResponse{
		Message: "User deleted successfully",
		UserID:  userID,
	})
}
