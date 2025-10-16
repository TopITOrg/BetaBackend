package controllers

import (
	"sport_platform/application/handlers"
	"sport_platform/internal/service_wrapper"

	"github.com/gin-gonic/gin"
)

func ClubController(engine *gin.Engine, wrapper *service_wrapper.Wrapper) {
	routerGroup := engine.Group("/clubs")
	routerGroup.POST("/create", func(context *gin.Context) {
		handlers.CreateClubHandler(context, wrapper)
	})
	routerGroup.GET("/", func(c *gin.Context) {
		handlers.GetClubHandler(c, wrapper)
	})
	routerGroup.DELETE("/delete", func(context *gin.Context) {
		handlers.DeleteClubHandler(context, wrapper)
	})
}
