package dto

import "simple_project/internal/util"

type KafkaMessage struct {
	Key   []byte
	Value []byte
}
type UserAndClientCreatedEvent struct {
	Username   string `json:"username"`
	Email      string `json:"email"`
	Name       string `json:"name"`
	Surname    string `json:"surname"`
	MiddleName string `json:"middleName"`
}

func ToUserAndClientKafkaEvent(payload *UserAndClient) *UserAndClientCreatedEvent {
	return &UserAndClientCreatedEvent{
		Username:   util.SafeString(payload.Username),
		Email:      util.SafeString(payload.Email),
		Name:       util.SafeString(payload.Name),
		Surname:    util.SafeString(payload.Surname),
		MiddleName: util.SafeString(payload.MiddleName),
	}
}
