package validation

import (
	"fmt"
	"net/http"
	"sport_platform/application/models/create_club"
	"sport_platform/application/models/update_club"
	"sport_platform/internal/service_wrapper"

	"github.com/gin-gonic/gin"
)

func ValidateClub(ctx *gin.Context, wrapper *service_wrapper.Wrapper, request create_club.CreateClubRequest) bool {
	nameExists, nameExistenceError := wrapper.Db.Queries.CheckExistsClName(ctx, request.Name)
	if nameExistenceError != nil {
		fmt.Printf("error happened while checking club name uniqueness: %s\n", nameExistenceError)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unknown error",
		})
		return false
	}
	if nameExists != 0 {
		ctx.JSON(http.StatusConflict, gin.H{
			"message": "Club with this name already exists",
		})
		return false
	}
	return true
}

func ValidateTeacherID(ctx *gin.Context, wrapper *service_wrapper.Wrapper, request update_club.UpdateClubRequest) (bool, bool) {
	teacherIdExists, teacherIdExistenceError := wrapper.Db.Queries.CheckTeacherIdExists(ctx, request.TeacherID)
	if teacherIdExistenceError != nil {
		fmt.Printf("error happened while validating teacher id: %s\n", teacherIdExistenceError)
		return false, true
	}
	if teacherIdExists != 1 {
		return false, false
	}
	return true, false
}

func ValidateSportTypeID(ctx *gin.Context, wrapper *service_wrapper.Wrapper, request update_club.UpdateClubRequest) (bool, bool) {
	sportTypeIdExists, sportTypeIdExistenceError := wrapper.Db.Queries.CheckSportTypeIdExists(ctx, request.SportTypeID)
	if sportTypeIdExistenceError != nil {
		fmt.Printf("error happened while validating sport type id: %s\n", sportTypeIdExistenceError)
		return false, true
	}
	if sportTypeIdExists != 1 {
		return false, false
	}
	return true, false
}

func ValidateEducationLevelID(ctx *gin.Context, wrapper *service_wrapper.Wrapper, request update_club.UpdateClubRequest) (bool, bool) {
	educationLevelIdExists, educationLevelExistenceError := wrapper.Db.Queries.CheckEducationLevelIdExists(ctx, request.EducationLevelID)
	if educationLevelExistenceError != nil {
		fmt.Printf("error happened while validating education level id: %s\n", educationLevelExistenceError)
		return false, true
	}
	if educationLevelIdExists != 1 {
		return false, false
	}
	return true, false
}
