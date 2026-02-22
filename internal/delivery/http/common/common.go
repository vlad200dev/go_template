package common

import (
	"simple_project/internal/dto"
	"time"

	"github.com/gofiber/fiber/v2"
)

func JSONResponse[T any](c *fiber.Ctx, traceId string, status int, data T, info map[string]any) error {
	resp := dto.Response[T]{
		Data:    data,
		Info:    info,
		Time:    time.Now().UTC(),
		TraceId: traceId,
	}

	c.Set("Cache-Control", "no-store")
	c.Set("X-Content-Type-Options", "nosniff")
	c.Status(status)
	c.Type("json", "utf-8")

	return c.JSON(resp)
}

func JSONError(c *fiber.Ctx, traceId string, status int, message string) error {
	resp := dto.Response[any]{
		Data: nil,
		Info: map[string]any{
			"error": message,
		},
		Time:    time.Now().UTC(),
		TraceId: traceId,
	}

	c.Set("Cache-Control", "no-store")
	c.Set("X-Content-Type-Options", "nosniff")
	c.Status(status)
	c.Type("json", "utf-8")

	return c.JSON(resp)
}
