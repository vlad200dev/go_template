package common

import (
	"simple_project/internal/delivery/http/middleware"
	"simple_project/internal/dto"
	"time"

	"github.com/gofiber/fiber/v2"
)

func JSONResponse[T any](c *fiber.Ctx, status int, data T, info map[string]any) error {
	traceID := middleware.GetTraceID(c.UserContext())

	resp := dto.Response[T]{
		Data:    data,
		Info:    info,
		Time:    time.Now().UTC(),
		TraceId: traceID,
	}

	c.Set("Cache-Control", "no-store")
	c.Set("X-Content-Type-Options", "nosniff")
	c.Status(status)
	c.Type("json", "utf-8")

	return c.JSON(resp)
}

func JSONError(c *fiber.Ctx, status int, message string) error {
	traceID := middleware.GetTraceID(c.UserContext())

	resp := dto.Response[any]{
		Data: nil,
		Info: map[string]any{
			"error": message,
		},
		Time:    time.Now().UTC(),
		TraceId: traceID,
	}

	return c.Status(status).JSON(resp)
}
