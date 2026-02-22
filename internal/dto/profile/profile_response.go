package profile

import (
	"simple_project/internal/domain/profile"
)

type ProfileResponse struct {
	UserId   int    `json:"user_id,omitempty"`
	Logo     string `json:"logo,omitempty"`
	Email    string `json:"email,omitempty"`
	Username string `json:"username,omitempty"`
}

func ToProfileResponse(u *profile.Profile) ProfileResponse {
	return ProfileResponse{
		UserId: u.UserId,
		Logo:   u.Logo,
	}
}

func ToProfileWithUserResponse(u *profile.ProfileWithUser) ProfileResponse {
	return ProfileResponse{
		UserId:   u.User.Id,
		Email:    u.User.Email,
		Username: u.User.Username,
		Logo:     u.Profile.Logo,
	}
}
