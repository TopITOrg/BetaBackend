package delete_user

type DeleteUserResponse struct {
	Message string `json:"message"`
	UserID  int64  `json:"user_id"`
}
