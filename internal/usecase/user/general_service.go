package user

import (
	"context"
	"fmt"
	"simple_project/internal/domain/user"
)

type UserGeneralService struct {
	userDbService *user.UserDbService
}

func NewUserGeneralService(userDbService *user.UserDbService) *UserGeneralService {
	return &UserGeneralService{userDbService: userDbService}
}

func (s *UserGeneralService) GetUserByID(ctx context.Context, id int) (*user.User, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid user id: %d", id)
	}
	return s.userDbService.GetUserByID(ctx, id)
}

func (s *UserGeneralService) CreateUser(ctx context.Context, user *user.User) error {
	if user == nil {
		return fmt.Errorf("user cannot be nil")
	}
	return s.userDbService.CreateUser(ctx, user)
}

func (s *UserGeneralService) UpdateUser(ctx context.Context, user *user.User) error {
	if user == nil {
		return fmt.Errorf("user cannot be nil")
	}
	return s.userDbService.UpdateUser(ctx, user)
}

func (s *UserGeneralService) DeleteUser(ctx context.Context, id int) error {
	return s.userDbService.DeleteUser(ctx, id)
}

func (s *UserGeneralService) ListUsers(ctx context.Context) ([]*user.User, error) {
	return s.userDbService.ListUsers(ctx)
}
