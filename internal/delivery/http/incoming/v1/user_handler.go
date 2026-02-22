package v1

import (
	entity "simple_project/internal/domain/user"
	"simple_project/internal/dto"
	userDto "simple_project/internal/dto/user"
	service "simple_project/internal/usecase/user"
	"strconv"
	"time"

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
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "cannot parse json"})
	}

	if err := h.service.CreateUser(ctx, &user); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	userResponseDto := userDto.ToUserResponse(&user)
	resp := dto.Response[userDto.UserResponse]{
		Data: userResponseDto,
		Info: map[string]any{
			"count": 1,
		},
		Time: time.Now(),
	}

	c.Set("Cache-Control", "no-store")
	c.Set("X-Content-Type-Options", "nosniff")
	c.Status(fiber.StatusOK)
	c.Type("json", "utf-8")
	return c.JSON(resp)
}

func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	ctx := c.UserContext()
	param := c.Params("id")
	id, err := strconv.Atoi(param)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}

	user, err := h.service.GetUserByID(ctx, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if user == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
	}

	userResponseDto := userDto.ToUserResponse(user)
	resp := dto.Response[userDto.UserResponse]{
		Data: userResponseDto,
		Info: map[string]any{
			"count": 1,
		},
		Time: time.Now(),
	}

	c.Set("Cache-Control", "no-store")
	c.Set("X-Content-Type-Options", "nosniff")
	c.Status(fiber.StatusOK)
	c.Type("json", "utf-8")
	return c.JSON(resp)
}

func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	ctx := c.UserContext()
	param := c.Params("id")
	id, err := strconv.Atoi(param)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}

	var user entity.User
	if err := c.BodyParser(&user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "cannot parse json"})
	}
	user.Id = id

	if err := h.service.UpdateUser(ctx, &user); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	userResponseDto := userDto.ToUserResponse(&user)
	resp := dto.Response[userDto.UserResponse]{
		Data: userResponseDto,
		Info: map[string]any{
			"count": 1,
		},
		Time: time.Now(),
	}

	c.Set("Cache-Control", "no-store")
	c.Set("X-Content-Type-Options", "nosniff")
	c.Status(fiber.StatusOK)
	c.Type("json", "utf-8")
	return c.JSON(resp)
}

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	ctx := c.UserContext()
	param := c.Params("id")
	id, err := strconv.Atoi(param)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}

	if err := h.service.DeleteUser(ctx, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	c.Set("Cache-Control", "no-store")
	c.Set("X-Content-Type-Options", "nosniff")
	return c.SendStatus(fiber.StatusOK)
}

func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	ctx := c.UserContext()
	users, err := h.service.ListUsers(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	userResponseDtos := make([]userDto.UserResponse, 0, len(users))
	for _, user := range users {
		userResponseDtos = append(userResponseDtos, userDto.ToUserResponse(user))
	}
	resp := dto.Response[[]userDto.UserResponse]{
		Data: userResponseDtos,
		Info: map[string]any{
			"count": len(userResponseDtos),
		},
		Time: time.Now(),
	}

	c.Set("Cache-Control", "no-store")
	c.Set("X-Content-Type-Options", "nosniff")
	c.Status(fiber.StatusOK)
	c.Type("json", "utf-8")
	return c.JSON(resp)
}
