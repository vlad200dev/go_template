package usecase

import (
	"context"
	"fmt"
	"simple_project/internal/delivery/http/outgoing"
	"simple_project/internal/dto"
)

type ExternalMockoonService struct {
	mockoon *outgoing.ExternalMockoonService
}

func NewExternalService(mockoon *outgoing.ExternalMockoonService) *ExternalMockoonService {
	return &ExternalMockoonService{mockoon: mockoon}
}

func (s *ExternalMockoonService) GetMockoonResponse(ctx context.Context) (*dto.MockoonGetResponse, error) {
	resp, err := s.mockoon.MakeGetRequest(ctx, "/api/v1/get")
	if err != nil {
		return nil, fmt.Errorf("mockoon request failed: %w", err)
	}

	return resp, nil
}
