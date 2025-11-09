package create_club_join_request

import "github.com/jackc/pgx/v5/pgtype"

type CreateClubJoinRequestResponse struct {
	ID        int64
	ClubID    int64
	ClubName  *string
	UserID    int64
	UserName  *string
	Status    string
	CreatedAt pgtype.Timestamp
	UpdatedAt pgtype.Timestamp
	IsDeleted bool
}
