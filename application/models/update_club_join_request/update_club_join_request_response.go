package update_club_join_request

import (
	"sport_platform/application/models/shared"
	"time"
)

type UpdateClubJoinRequestResponse struct {
	ID        int64                        `json:"id,omitempty"`
	ClubID    int64                        `json:"club_id,omitempty"`
	ClubName  string                       `json:"club_name,omitempty"`
	UserID    int64                        `json:"user_id,omitempty"`
	UserName  string                       `json:"user_name,omitempty"`
	Status    shared.ClubJoinRequestStatus `json:"status,omitempty"`
	CreatedAt time.Time                    `json:"created_at"`
	UpdatedAt time.Time                    `json:"updated_at"`
}
