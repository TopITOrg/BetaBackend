package handlers

import (
	"net/http"
	"sport_platform/application/models/get_workout"
	"sport_platform/internal/middleware"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
)

func GetWorkoutsByClubHandler(ctx *gin.Context, wrapper *service_wrapper.Wrapper) {
	_, exists := ctx.Get(middleware.ClaimsKey)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"message": "Unauthorized"})
		return
	}

	var request get_workout.GetWorkoutsByClubRequest

	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid request format",
		})
		return
	}

	limit := int32(100)
	if request.Limit != nil && *request.Limit > 0 {
		limit = *request.Limit
	}

	offset := int32(0)
	if request.Offset != nil && *request.Offset >= 0 {
		offset = *request.Offset
	}

	params := db_queries.GetWorkoutsByClubIDParams{
		ClubID:      request.ClubID,
		DateFrom:    request.DateFrom,
		DateTo:      request.DateTo,
		Cancelled:   request.Cancelled,
		OffsetValue: &offset,
		LimitValue:  &limit,
	}

	workoutsDB, err := wrapper.Db.Queries.GetWorkoutsByClubID(ctx, params)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Error fetching workouts",
		})
		return
	}

	workoutsResponse := make([]gin.H, 0, len(workoutsDB))
	for _, w := range workoutsDB {
		if w.StartDate == nil || w.EndDate == nil {
			continue
		}

		workoutsResponse = append(workoutsResponse, gin.H{
			"id":         w.ID,
			"club_id":    w.ClubID,
			"club_name":  w.ClubName,
			"start_date": w.StartDate,
			"end_date":   w.EndDate,
			"cancelled":  w.Cancelled,
			"created_at": w.CreatedAt,
			"updated_at": w.UpdatedAt,
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"workouts": workoutsResponse,
		"count":    len(workoutsResponse),
		"message":  "Success",
	})
}
