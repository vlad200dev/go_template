package middleware

import (
	logging "simple_project/internal/util"

	"github.com/gofiber/fiber/v2"
)

func RequestBodyLogger(log logging.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		body := c.Body()
		log.Info("Request Body: %s", string(body))
		return c.Next()
	}
}

func ResponseBodyLogger(log logging.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := c.Next()
		log.Info("Response Body: %s", string(c.Response().Body()))
		return err
	}
}
