package handlers

import (
	"fmt"
	"net/http"
	"sport_platform/application/models/delete_user"
	"sport_platform/internal/service_wrapper"

	"github.com/gin-gonic/gin"
)

func DeleteUserHandler(cxt *gin.Context, wrapper *service_wrapper.Wrapper) {
	var request delete_user.DeleteUserRequest
	if err := cxt.ShouldBind(&request); err != nil {
		cxt.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("%v", err),
		})
		return
	}

}
