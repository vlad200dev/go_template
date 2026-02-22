package profile

import (
	"context"
	"fmt"
	"simple_project/internal/domain/profile"
)

type ProfileGeneralService struct {
	profileDbService *profile.ProfileDbService
}

func NewProfileGeneralService(profileDbService *profile.ProfileDbService) *ProfileGeneralService {
	return &ProfileGeneralService{profileDbService: profileDbService}
}

func (s *ProfileGeneralService) GetProfile(ctx context.Context, id int) (*profile.ProfileWithUser, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid profile id: %d", id)
	}
	return s.profileDbService.GetProfile(ctx, id)
}

func (s *ProfileGeneralService) CreateProfile(ctx context.Context, profile *profile.Profile) error {
	return s.profileDbService.CreateProfile(ctx, profile)
}

func (s *ProfileGeneralService) UpdateProfile(ctx context.Context, profile *profile.Profile) error {
	return s.profileDbService.UpdateProfile(ctx, profile)
}

func (s *ProfileGeneralService) DeleteProfile(ctx context.Context, id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid profile id: %d", id)
	}
	return s.profileDbService.DeleteProfile(ctx, id)
}

func (s *ProfileGeneralService) ListProfiles(ctx context.Context) ([]*profile.ProfileWithUser, error) {
	return s.profileDbService.ListProfiles(ctx)
}
