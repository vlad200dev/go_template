package dto

import "time"

type ProfileResponseSwagger struct {
	Data    ProfileResponse `json:"data"`
	Info    map[string]any  `json:"info,omitempty"`
	Time    time.Time       `json:"time"`
	TraceId string          `json:"trace_id"`
}

type UserResponseSwagger struct {
	Data    UserResponse   `json:"data"`
	Info    map[string]any `json:"info,omitempty"`
	Time    time.Time      `json:"time"`
	TraceId string         `json:"trace_id"`
}

type UserAndClientResponseSwagger struct {
	Username   *string `json:"username"`
	Email      *string `json:"email"`
	Password   *string `json:"password"`
	Name       *string `json:"name"`
	Surname    *string `json:"surname"`
	MiddleName *string `json:"middleName"`
}
