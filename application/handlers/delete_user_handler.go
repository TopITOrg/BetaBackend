package handlers

import (
	"fmt"
	"net/http"
	"sport_platform/application/models/delete_user"
	"sport_platform/internal/service_wrapper"

	"github.com/gin-gonic/gin"
)

func DeleteUserHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {
	var request delete_user.DeleteUserRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("%v", err),
		})
		return
	}

	userID := request.ID

	currentUser, GetUserError := wrapper.Db.Queries.GetUserById(ctx, userID)
	if GetUserError != nil {
		fmt.Println(GetUserError)
		ctx.JSON(http.StatusNotFound, gin.H{
			"message": "Unknown error",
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
