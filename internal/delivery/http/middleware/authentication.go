package middleware

import (
	"errors"
	"simple_project/internal/configs"
	"simple_project/internal/delivery/http/common"
	"simple_project/internal/dto"
	"simple_project/internal/infrastructure"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(redis *infrastructure.RedisClient, cfg *configs.AppProps) fiber.Handler {
	secret := []byte(cfg.TokenSecret)
	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithLeeway(5*time.Second),
	)

	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			return common.JSONError(c, GetTraceID(c.UserContext()), fiber.StatusUnauthorized, "missing bearer token")
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		token, err := parser.ParseWithClaims(
			tokenString,
			&dto.Claims{},
			func(token *jwt.Token) (interface{}, error) {
				return secret, nil
			},
		)

		if err != nil {
			if errors.Is(err, jwt.ErrTokenExpired) {
				return common.JSONError(c, GetTraceID(c.UserContext()), fiber.StatusUnauthorized, "token expired")

			}
			return common.JSONError(c, GetTraceID(c.UserContext()), fiber.StatusUnauthorized, "invalid token")
		}

		if !token.Valid {
			return common.JSONError(c, GetTraceID(c.UserContext()), fiber.StatusUnauthorized, "invalid token")
		}

		claims, ok := token.Claims.(*dto.Claims)
		if !ok {
			return common.JSONError(c, GetTraceID(c.UserContext()), fiber.StatusUnauthorized, "invalid token claims")
		}

		key := "auth:token:" + claims.ID
		exists, err := redis.Exists(c.UserContext(), key)
		if err != nil {
			return common.JSONError(c, GetTraceID(c.UserContext()), fiber.StatusInternalServerError, "internal error")
		}
		if !exists {
			return common.JSONError(c, GetTraceID(c.UserContext()), fiber.StatusUnauthorized, "token revoked or expired")
		}

		c.Locals("user_id", claims.UserID)
		return c.Next()
	}
}
