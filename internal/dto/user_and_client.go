package dto

import (
	"simple_project/internal/domain/client"
	"simple_project/internal/domain/user"
	"simple_project/internal/util"
)

type UserAndClient struct {
	Username   *string `json:"username"`
	Email      *string `json:"email"`
	Password   *string `json:"password"`
	Name       *string `json:"name"`
	Surname    *string `json:"surname"`
	MiddleName *string `json:"middleName"`
}

func (u *UserAndClient) Validate() error {
	fields := map[string]*string{
		"username": u.Username,
		"email":    u.Email,
		"password": u.Password,
		"name":     u.Name,
		"surname":  u.Surname,
	}

	for name, value := range fields {
		if err := util.ValidateRequiredString(value, name); err != nil {
			return err
		}
	}

	return nil
}

func (u *UserAndClient) ToUserEntity() *user.User {
	return &user.User{
		Username: *u.Username,
		Email:    *u.Email,
		Password: *u.Password,
	}
}

func (u *UserAndClient) ToClientEntity() *client.Client {
	return &client.Client{
		Name:       *u.Name,
		Surname:    *u.Surname,
		MiddleName: deref(u.MiddleName),
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
