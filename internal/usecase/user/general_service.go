package user

import (
	"context"
	"fmt"
	"simple_project/internal/domain/user"
	"simple_project/internal/usecase"
	"strconv"
)

type UserGeneralService struct {
	userDbService *user.UserDbService
	redisService  *usecase.RedisService
}

func NewUserGeneralService(userDbService *user.UserDbService, redisService *usecase.RedisService) *UserGeneralService {
	return &UserGeneralService{userDbService: userDbService, redisService: redisService}
}

func (s *UserGeneralService) GetUserByID(ctx context.Context, id int) (*user.User, error) {
	if err := s.redisService.Set(ctx, fmt.Sprintf("user:%d", id), strconv.Itoa(id)); err != nil {
		return nil, fmt.Errorf("failed to set user in redis: %w", err)
	}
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
