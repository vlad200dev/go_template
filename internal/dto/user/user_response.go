package user

import "simple_project/internal/domain/user"

type UserResponse struct {
	Username string `json:"username"`
	Email    string `json:"email"`
}

func ToUserResponse(u *user.User) UserResponse {
	return UserResponse{
		Username: u.Username,
		Email:    u.Email,
	}
}
