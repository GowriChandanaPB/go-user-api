package middleware

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {

		requestID := strconv.FormatUint(c.Context().ID(), 10)
		c.Set("X-Request-ID", requestID)

		return c.Next()
	}
}
