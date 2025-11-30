package shared

type ClubJoinRequestStatus string

const (
	Submitted ClubJoinRequestStatus = "Submitted"
	Rejected                        = "Rejected"
	Accepted                        = "Accepted"
)
