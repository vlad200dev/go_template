package v1

import (
	"encoding/base64"
	"simple_project/internal/delivery/http/common"
	"simple_project/internal/delivery/http/middleware"
	"simple_project/internal/dto"
	"simple_project/internal/usecase"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	authenticationService *usecase.AuthService
}

func NewAuthHandler(authenticationService *usecase.AuthService) *AuthHandler {
	return &AuthHandler{authenticationService: authenticationService}
}

// InitAuthentication godoc
// @Summary      Authenticate
// @Description  Authenticate
// @Tags         authentication
// @Accept       json
// @Produce      json
// @Success      200  {object}  dto.AuthResponse
// @Failure      404  {object}  dto.AuthResponse
// @Security     BearerAuth
// @Router       /auth/login [post]
func (h *AuthHandler) InitAuthentication(c *fiber.Ctx) error {
	context := c.UserContext()
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusUnauthorized, "Unauthorized")
	}

	if !strings.HasPrefix(authHeader, "Basic ") {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusUnauthorized, "Unauthorized")
	}

	encoded := strings.TrimPrefix(authHeader, "Basic ")

	decodedBytes, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusUnauthorized, "Unauthorized")
	}

	parts := strings.SplitN(string(decodedBytes), ":", 2)
	if len(parts) != 2 {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusUnauthorized, "Unauthorized")
	}

	login := parts[0]
	password := parts[1]

	token, err := h.authenticationService.Login(context, login, password)
	if err != nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusUnauthorized, "Unauthorized")
	}

	return common.JSONResponse[dto.AuthResponse](
		c,
		middleware.GetTraceID(c.UserContext()),
		fiber.StatusOK,
		dto.AuthResponse{
			Login:       login,
			AccessToken: token,
		},
		nil,
	)
}
