package middleware

import (
	logging "simple_project/internal/util"

	"github.com/gofiber/fiber/v2"
)

func RequestBodyLogger(log logging.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		traceID := GetTraceID(c.UserContext())
		body := c.Body()
		log.Info("trace_id=%s request_body=%s", traceID, string(body))
		return c.Next()
	}
}

func ResponseBodyLogger(log logging.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := c.Next()

		traceID := GetTraceID(c.UserContext())
		respBody := c.Response().Body()

		log.Info("trace_id=%s response_body=%s", traceID, string(respBody))

		return err
	}
}
