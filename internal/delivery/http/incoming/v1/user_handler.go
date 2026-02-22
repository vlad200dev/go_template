package v1

import (
	"simple_project/internal/delivery/http/common"
	"simple_project/internal/delivery/http/middleware"
	entity "simple_project/internal/domain/user"
	"simple_project/internal/dto"
	service "simple_project/internal/usecase"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type UserHandler struct {
	service *service.UserGeneralService
}

func NewUserHandler(service *service.UserGeneralService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	ctx := c.UserContext()
	var user entity.User
	if err := c.BodyParser(&user); err != nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusBadRequest, "cannot parse json")
	}

	if err := h.service.CreateUser(ctx, &user); err != nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusInternalServerError, err.Error())
	}

	userResponseDto := dto.ToUserResponse(&user)
	return common.JSONResponse(
		c,
		middleware.GetTraceID(c.UserContext()),
		fiber.StatusOK,
		userResponseDto,
		map[string]any{"count": 1},
	)
}

func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	ctx := c.UserContext()
	param := c.Params("id")
	id, err := strconv.Atoi(param)
	if err != nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusBadRequest, "invalid id")
	}

	user, err := h.service.GetUserByID(ctx, id)
	if err != nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusInternalServerError, err.Error())
	}
	if user == nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusBadRequest, "user not found")
	}

	userResponseDto := dto.ToUserResponse(user)
	return common.JSONResponse(
		c,
		middleware.GetTraceID(c.UserContext()),
		fiber.StatusOK,
		userResponseDto,
		map[string]any{"count": 1},
	)
}

func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	ctx := c.UserContext()
	param := c.Params("id")
	id, err := strconv.Atoi(param)
	if err != nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusBadRequest, "invalid id")
	}

	var user entity.User
	if err := c.BodyParser(&user); err != nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusBadRequest, "cannot parse json")
	}
	user.Id = id

	if err := h.service.UpdateUser(ctx, &user); err != nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusInternalServerError, err.Error())
	}

	userResponseDto := dto.ToUserResponse(&user)
	return common.JSONResponse(
		c,
		middleware.GetTraceID(c.UserContext()),
		fiber.StatusOK,
		userResponseDto,
		map[string]any{"count": 1},
	)
}

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	ctx := c.UserContext()
	param := c.Params("id")
	id, err := strconv.Atoi(param)
	if err != nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusBadRequest, "invalid id")
	}

	if err := h.service.DeleteUser(ctx, id); err != nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusInternalServerError, err.Error())
	}

	return common.JSONResponse[any](
		c,
		middleware.GetTraceID(c.UserContext()),
		fiber.StatusOK,
		nil,
		map[string]any{
			"deleted": true,
		},
	)
}

func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	ctx := c.UserContext()
	users, err := h.service.ListUsers(ctx)
	if err != nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusInternalServerError, err.Error())
	}

	userResponseDtos := make([]dto.UserResponse, 0, len(users))
	for _, user := range users {
		userResponseDtos = append(userResponseDtos, dto.ToUserResponse(user))
	}

	return common.JSONResponse(
		c,
		middleware.GetTraceID(c.UserContext()),
		fiber.StatusOK,
		userResponseDtos,
		map[string]any{"count": len(userResponseDtos)},
	)
}
