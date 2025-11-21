package validation

import (
	"database/sql"
	"errors"
	"sport_platform/application/models/claims"
	"sport_platform/application/models/shared"
	"sport_platform/internal/service_wrapper"
	"sport_platform/internal/sqlc/db_queries"

	"github.com/gin-gonic/gin"
)

func CheckWorkoutAccess(ctx *gin.Context, wrapper *service_wrapper.Wrapper, userClaims claims.UserClaims, clubID int64) (bool, error) {
	if userClaims.Role == shared.Admin {
		return true, nil
	}

	isTeacher, checkTeacherErr := wrapper.Db.Queries.CheckUserClubTrainer(ctx, db_queries.CheckUserClubTrainerParams{
		ID:        clubID,
		TeacherID: userClaims.ID,
	})
	if checkTeacherErr != nil && !errors.Is(checkTeacherErr, sql.ErrNoRows) {
		return false, checkTeacherErr
	}
	if isTeacher {
		return true, nil
	}

	isMember, checkMemberErr := wrapper.Db.Queries.CheckUserClubMember(ctx, db_queries.CheckUserClubMemberParams{
		ClubID: clubID,
		UserID: userClaims.ID,
	})
	if checkMemberErr != nil && !errors.Is(checkMemberErr, sql.ErrNoRows) {
		return false, checkMemberErr
	}

	return isMember, nil
}
