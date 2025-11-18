package controllers

import (
	"sport_platform/application/handlers"
	"sport_platform/internal/service_wrapper"

	"github.com/gin-gonic/gin"
)

func ClubJoinRequestController(engine *gin.Engine, wrapper *service_wrapper.Wrapper) {
	routerGroup := engine.Group("/club-join-requests")

	routerGroup.GET("/club/:clubId", func(context *gin.Context) {
		handlers.GetClubJoinRequestsHandler(context, wrapper)
	})

	routerGroup.GET("/user/:userId", func(context *gin.Context) {
		handlers.GetClubJoinRequestsHandler(context, wrapper)
	})

	routerGroup.GET("/:id", func(context *gin.Context) {
		handlers.GetClubJoinRequestsHandler(context, wrapper)
	})

	routerGroup.GET("/", func(context *gin.Context) {
		handlers.GetClubJoinRequestsHandler(context, wrapper)
	})
}
