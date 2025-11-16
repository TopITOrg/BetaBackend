package update_club_join_request

import "github.com/jackc/pgx/v5/pgtype"

type UpdateClubJoinRequestResponse struct {
	ID        int64            `json:"id,omitempty"`
	ClubID    int64            `json:"club_id,omitempty"`
	ClubName  string           `json:"club_name,omitempty"`
	UserID    int64            `json:"user_id,omitempty"`
	UserName  string           `json:"user_name,omitempty"`
	Status    string           `json:"status,omitempty"`
	CreatedAt pgtype.Timestamp `json:"created_at"`
	UpdatedAt pgtype.Timestamp `json:"updated_at"`
	IsDeleted bool             `json:"is_deleted,omitempty"`
}
