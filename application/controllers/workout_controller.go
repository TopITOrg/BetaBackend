// application/controllers/workout_controller.go
package controllers

import (
	"sport_platform/application/handlers"
	"sport_platform/internal/service_wrapper"

	"github.com/gin-gonic/gin"
)

func WorkoutController(engine *gin.Engine, wrapper *service_wrapper.Wrapper) {
	routerGroup := engine.Group("/workouts")
	routerGroup.PUT("/:id", func(context *gin.Context) {
		handlers.UpdateWorkoutHandler(context, wrapper)
	})
	routerGroup.PATCH("/:id", func(context *gin.Context) {
		handlers.UpdateWorkoutHandler(context, wrapper)
	})
}
