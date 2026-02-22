package user

import (
	"context"

	"golang.org/x/crypto/bcrypt"
)

type UserDbService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *UserDbService {
	return &UserDbService{repo: repo}
}

func (s *UserDbService) CreateUser(ctx context.Context, user *User) error {
	hashedPassword, er := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if er != nil {
		return er
	}
	user.Password = string(hashedPassword)
	return s.repo.Create(ctx, user)
}

func (s *UserDbService) GetUserByID(ctx context.Context, id int) (*User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *UserDbService) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	return s.repo.GetByUsername(ctx, username)
}

func (s *UserDbService) UpdateUser(ctx context.Context, user *User) error {
	return s.repo.Update(ctx, user)
}

func (s *UserDbService) DeleteUser(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}

func (s *UserDbService) ListUsers(ctx context.Context) ([]*User, error) {
	return s.repo.List(ctx)
}

func (s *UserDbService) UserExists(ctx context.Context, id int) (bool, error) {
	return s.repo.UserExists(ctx, id)
}
