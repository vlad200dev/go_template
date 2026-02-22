package usecase

import (
	"context"
	"fmt"
	"simple_project/internal/configs"
	"simple_project/internal/domain/user"
	"simple_project/internal/dto"
	"simple_project/internal/infrastructure"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo user.UserRepository
	redis    *infrastructure.RedisClient
	cfg      *configs.AppProps
	secret   []byte
	ttl      time.Duration
}

func NewAuthService(userRepo user.UserRepository, redis *infrastructure.RedisClient, cfg *configs.AppProps) *AuthService {
	return &AuthService{userRepo: userRepo,
		redis:  redis,
		cfg:    cfg,
		secret: []byte(cfg.TokenSecret),
		ttl:    time.Duration(cfg.TokenTTL) * time.Second,
	}
}

func (s *AuthService) Login(ctx context.Context, login, password string) (string, error) {
	user, err := s.userRepo.GetByUsername(ctx, login)
	if err != nil {
		return "", fmt.Errorf("invalid credentials: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", fmt.Errorf("invalid credentials: %w", err)
	}

	jti := uuid.NewString()
	now := time.Now()

	claims := dto.Claims{
		UserID: strconv.Itoa(user.Id),
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signed, err := token.SignedString(s.secret)
	if err != nil {
		return "", err
	}

	key := "auth:token:" + jti
	if err := s.redis.Set(ctx, key, "1", s.ttl).Err(); err != nil {
		return "", err
	}

	return signed, nil
}

func (s *AuthService) Logout(ctx context.Context, jti string) error {
	key := "auth:token:" + jti
	return s.redis.Del(ctx, key).Err()
}
