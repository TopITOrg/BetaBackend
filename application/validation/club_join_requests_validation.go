package validation

import (
	"fmt"
	"sport_platform/application/models/update_club_join_request"
	"sport_platform/internal/service_wrapper"

	"github.com/gin-gonic/gin"
)

func ValidateClubJoinRequestExistsByID(ctx *gin.Context, wrapper *service_wrapper.Wrapper, request update_club_join_request.UpdateClubJoinRequestRequest) (bool, bool) {
	cjrExists, cjrExistenceError := wrapper.Db.Queries.CheckExistsClubJoinRequestByID(ctx, request.ID)
	if cjrExistenceError != nil {
		fmt.Printf("error happened while checking club uniqueness: %s\n", cjrExistenceError)
		return false, true
	}
	if cjrExists != 1 {
		return false, false
	}
	return true, false
}
