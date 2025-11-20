package get_club

import "sport_platform/internal/sqlc/db_queries"

type GetClubsResponse struct {
	Clubs []db_queries.GetClubsRow `json:"clubs"`
}
