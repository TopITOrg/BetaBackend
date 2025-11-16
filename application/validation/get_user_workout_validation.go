package validation

import (
	"database/sql"
	"errors"
	"fmt"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/shared"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
)

func CheckUserWorkoutsAccess(ctx *gin.Context, wrapper *service_wrapper.Wrapper, userClaims claims.UserClaims, requestedUserID int64) (bool, error) {
	if userClaims.Role == shared.Admin {
		return true, nil
	}

	if userClaims.ID == requestedUserID {
		return true, nil
	}

	userClub, err := wrapper.Db.Queries.GetUserClub(ctx, requestedUserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("error getting user club: %w", err)
	}

	isTrainer, err := wrapper.Db.Queries.CheckUserClubTrainer(ctx, db_queries.CheckUserClubTrainerParams{
		ID:        userClub,
		TeacherID: userClaims.ID,
	})
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, fmt.Errorf("error checking trainer status: %w", err)
	}

	return isTrainer, nil
}
