package create_club_join_request

import (
	"sport_platform/application/models/shared"
	"time"
)

type CreateClubJoinRequestResponse struct {
	ID        int64                        `json:"id"`
	ClubID    int64                        `json:"club_id"`
	ClubName  string                       `json:"club_name,omitempty"`
	UserID    int64                        `json:"user_id"`
	UserName  string                       `json:"user_name,omitempty"`
	Status    shared.ClubJoinRequestStatus `json:"status"`
	CreatedAt time.Time                    `json:"created_at"`
	UpdatedAt time.Time                    `json:"updated_at"`
}
