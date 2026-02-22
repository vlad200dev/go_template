package v1

import (
	entity "simple_project/internal/domain/profile"
	"simple_project/internal/dto"
	profileDto "simple_project/internal/dto/profile"
	profile "simple_project/internal/usecase/profile"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

type ProfileHandler struct {
	service *profile.ProfileGeneralService
}

func NewProfileHandler(service *profile.ProfileGeneralService) *ProfileHandler {
	return &ProfileHandler{service: service}
}

func (h *ProfileHandler) CreateProfile(c *fiber.Ctx) error {
	ctx := c.UserContext()
	var profile entity.Profile
	if err := c.BodyParser(&profile); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "cannot parse json"})
	}

	if err := h.service.CreateProfile(ctx, &profile); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	profileResponseDto := profileDto.ToProfileResponse(&profile)
	resp := dto.Response[profileDto.ProfileResponse]{
		Data: profileResponseDto,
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

func (h *ProfileHandler) GetProfile(c *fiber.Ctx) error {
	ctx := c.UserContext()
	param := c.Params("id")
	id, err := strconv.Atoi(param)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}

	profile, err := h.service.GetProfile(ctx, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if profile == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
	}

	profileResponseDto := profileDto.ToProfileWithUserResponse(profile)
	resp := dto.Response[profileDto.ProfileResponse]{
		Data: profileResponseDto,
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

func (h *ProfileHandler) UpdateProfile(c *fiber.Ctx) error {
	ctx := c.UserContext()
	param := c.Params("id")
	id, err := strconv.Atoi(param)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}

	var profile entity.Profile
	if err := c.BodyParser(&profile); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "cannot parse json"})
	}
	profile.ID = id

	if err := h.service.UpdateProfile(ctx, &profile); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	profileResponseDto := profileDto.ToProfileResponse(&profile)
	resp := dto.Response[profileDto.ProfileResponse]{
		Data: profileResponseDto,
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

func (h *ProfileHandler) DeleteProfile(c *fiber.Ctx) error {
	ctx := c.UserContext()
	param := c.Params("id")
	id, err := strconv.Atoi(param)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}

	if err := h.service.DeleteProfile(ctx, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *ProfileHandler) ListProfiles(c *fiber.Ctx) error {
	ctx := c.UserContext()
	profiles, err := h.service.ListProfiles(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	profileResponseDtos := make([]profileDto.ProfileResponse, 0, len(profiles))
	for _, profile := range profiles {
		profileResponseDtos = append(profileResponseDtos, profileDto.ToProfileWithUserResponse(profile))
	}
	resp := dto.Response[[]profileDto.ProfileResponse]{
		Data: profileResponseDtos,
		Info: map[string]any{
			"count": len(profileResponseDtos),
		},
		Time: time.Now(),
	}

	c.Set("Cache-Control", "no-store")
	c.Set("X-Content-Type-Options", "nosniff")
	c.Status(fiber.StatusOK)
	c.Type("json", "utf-8")
	c.Set("X-Total-Count", strconv.Itoa(len(profiles)))
	return c.JSON(resp)
}
