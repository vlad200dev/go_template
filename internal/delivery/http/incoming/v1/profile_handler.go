package v1

import (
	"simple_project/internal/delivery/http/common"
	"simple_project/internal/delivery/http/middleware"
	entity "simple_project/internal/domain/profile"
	"simple_project/internal/dto"
	profile "simple_project/internal/usecase"
	"strconv"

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
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusBadRequest, "cannot parse json")
	}

	if err := h.service.CreateProfile(ctx, &profile); err != nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusInternalServerError, err.Error())
	}

	profileResponseDto := dto.ToProfileResponse(&profile)
	return common.JSONResponse(
		c,
		middleware.GetTraceID(c.UserContext()),
		fiber.StatusOK,
		profileResponseDto,
		map[string]any{"count": 1},
	)
}

func (h *ProfileHandler) GetProfile(c *fiber.Ctx) error {
	ctx := c.UserContext()
	param := c.Params("id")
	id, err := strconv.Atoi(param)
	if err != nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusBadRequest, "invalid id")
	}

	profile, err := h.service.GetProfile(ctx, id)
	if err != nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusInternalServerError, err.Error())
	}
	if profile == nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusBadRequest, "user not found")
	}

	profileResponseDto := dto.ToProfileWithUserResponse(profile)
	return common.JSONResponse(
		c,
		middleware.GetTraceID(c.UserContext()),
		fiber.StatusOK,
		profileResponseDto,
		map[string]any{"count": 1},
	)
}

func (h *ProfileHandler) UpdateProfile(c *fiber.Ctx) error {
	ctx := c.UserContext()
	param := c.Params("id")
	id, err := strconv.Atoi(param)
	if err != nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusBadRequest, "invalid id")
	}

	var profile entity.Profile
	if err := c.BodyParser(&profile); err != nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusBadRequest, "cannot parse json")
	}
	profile.ID = id

	if err := h.service.UpdateProfile(ctx, &profile); err != nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusInternalServerError, err.Error())
	}

	profileResponseDto := dto.ToProfileResponse(&profile)
	return common.JSONResponse(
		c,
		middleware.GetTraceID(c.UserContext()),
		fiber.StatusOK,
		profileResponseDto,
		map[string]any{"count": 1},
	)
}

func (h *ProfileHandler) DeleteProfile(c *fiber.Ctx) error {
	ctx := c.UserContext()
	param := c.Params("id")
	id, err := strconv.Atoi(param)
	if err != nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusBadRequest, "invalid id")
	}

	if err := h.service.DeleteProfile(ctx, id); err != nil {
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

func (h *ProfileHandler) ListProfiles(c *fiber.Ctx) error {
	ctx := c.UserContext()
	profiles, err := h.service.ListProfiles(ctx)
	if err != nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusInternalServerError, err.Error())
	}

	profileResponseDtos := make([]dto.ProfileResponse, 0, len(profiles))
	for _, profile := range profiles {
		profileResponseDtos = append(profileResponseDtos, dto.ToProfileWithUserResponse(profile))
	}

	return common.JSONResponse(
		c,
		middleware.GetTraceID(c.UserContext()),
		fiber.StatusOK,
		profileResponseDtos,
		map[string]any{"count": len(profileResponseDtos)},
	)
}
