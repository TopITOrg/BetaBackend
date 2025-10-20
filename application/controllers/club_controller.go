package controllers

import (
	"sport_platform/application/handlers"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/validators"

	"github.com/gin-gonic/gin"
)

func ClubController(engine *gin.Engine, wrapper *service_wrapper.Wrapper, validators *validators.CustomValidators) {
	routerGroup := engine.Group("/clubs")
	routerGroup.DELETE("/delete", func(context *gin.Context) {
		handlers.DeleteClubHandler(context, wrapper, validators)
	})
}
