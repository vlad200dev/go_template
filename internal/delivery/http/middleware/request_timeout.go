package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/timeout"
)

func RequestTimeout(d time.Duration) fiber.Handler {
	return timeout.New(func(c *fiber.Ctx) error {
		return c.Next()
	}, d)
}
