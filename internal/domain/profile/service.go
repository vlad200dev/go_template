package profile

import (
	"context"
	"fmt"
	"simple_project/internal/domain/user"
	"simple_project/internal/util"
)

type ProfileDbService struct {
	userService *user.UserDbService
	repo        ProfileRepository
}

func NewProfileService(repo ProfileRepository, userService *user.UserDbService) *ProfileDbService {
	return &ProfileDbService{repo: repo, userService: userService}
}

func (s *ProfileDbService) GetProfile(ctx context.Context, id int) (*ProfileWithUser, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: %d", util.InvalidProfileError, id)
	}

	byID, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get profile by id: %w", err)
	}

	return byID, nil
}

func (s *ProfileDbService) CreateProfile(ctx context.Context, profile *Profile) error {
	if profile == nil {
		return fmt.Errorf("profile cannot be nil")
	}

	if _, err := s.userService.UserExists(ctx, profile.UserId); err != nil {
		return fmt.Errorf("failed to get user by id: %w", profile.UserId)
	}

	return s.repo.Create(ctx, profile)
}

func (s *ProfileDbService) UpdateProfile(ctx context.Context, profile *Profile) error {
	if profile == nil {
		return fmt.Errorf("profile cannot be nil")
	}

	if _, err := s.userService.UserExists(ctx, profile.UserId); err != nil {
		return fmt.Errorf("failed to get user by id: %w", profile.UserId)
	}

	return s.repo.Update(ctx, profile)
}

func (s *ProfileDbService) DeleteProfile(ctx context.Context, id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid profile id: %d", id)
	}

	return s.repo.Delete(ctx, id)
}

func (s *ProfileDbService) ListProfiles(ctx context.Context) ([]*ProfileWithUser, error) {
	return s.repo.List(ctx)
}
