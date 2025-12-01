package get_club_join_request

import (
	"sport_platform/application/models/shared"
	"sport_platform/internal/sqlc/db_queries"
	"time"
)

type GetClubJoinRequestResponse struct {
	ID        int64                        `json:"id,omitempty"`
	ClubID    int64                        `json:"club_id,omitempty"`
	ClubName  string                       `json:"club_name,omitempty"`
	UserID    int64                        `json:"user_id,omitempty"`
	UserName  string                       `json:"user_name,omitempty"`
	UserEmail string                       `json:"user_email,omitempty"`
	UserSnl   string                       `json:"user_snl,omitempty"`
	UserPhone string                       `json:"user_phone,omitempty"`
	GroupName string                       `json:"group_name,omitempty"`
	Status    shared.ClubJoinRequestStatus `json:"status,omitempty"`
	CreatedAt time.Time                    `json:"created_at"`
	UpdatedAt time.Time                    `json:"updated_at"`
}

type GetClubJoinRequestsResponse struct {
	ClubJoinRequests []db_queries.GetClubJoinRequestsRow `json:"club_join_requests"`
}
