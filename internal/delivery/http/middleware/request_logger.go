package middleware

import (
	logging "simple_project/internal/util"
	"time"

	"github.com/gofiber/fiber/v2"
)

func RequestTimeLogger(log logging.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		duration := time.Since(start)
		log.Info("[%s] %s %s - %v", c.IP(), c.Method(), c.Path(), duration)
		return err
	}
}
