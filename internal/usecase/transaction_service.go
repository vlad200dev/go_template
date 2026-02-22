package usecase

import (
	"context"
	"fmt"
	"simple_project/internal/domain/client"
	"simple_project/internal/domain/user"
	"simple_project/internal/dto"
	"simple_project/internal/util"
)

type TransactionService struct {
	txManager  *util.PgTransactionManager
	userRepo   user.UserRepository
	clientRepo client.ClientRepository
	mockoon    *ExternalMockoonService
}

func NewTransactionService(txManager *util.PgTransactionManager, userRepo user.UserRepository,
	clientRepo client.ClientRepository, mockoon *ExternalMockoonService) *TransactionService {
	return &TransactionService{
		txManager:  txManager,
		userRepo:   userRepo,
		clientRepo: clientRepo,
		mockoon:    mockoon,
	}
}

func (s *TransactionService) CreateTransaction(ctx context.Context, payload *dto.UserAndClient) error {
	response, err := s.mockoon.GetMockoonResponse(ctx)
	if err != nil {
		return err
	}
	fmt.Println(response)

	return s.txManager.WithinTransaction(ctx, func(ctx context.Context) error {
		userEntity := payload.ToUserEntity()
		if err := s.userRepo.Create(ctx, userEntity); err != nil {
			return err
		}

		clientEntity := payload.ToClientEntity()
		if err := s.clientRepo.Create(ctx, clientEntity); err != nil {
			return err
		}

		return nil
	})
}
