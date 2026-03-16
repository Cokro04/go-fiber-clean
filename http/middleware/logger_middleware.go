package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// Logger — inject request_id ke locals, bawa ke semua log dalam 1 request
func Logger(log *zap.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		requestID := c.Get("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}

		reqLog := log.With(
			zap.String("request_id", requestID),
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.String("ip", c.IP()),
		)
		c.Locals("logger", reqLog)
		c.Set("X-Request-ID", requestID)

		reqLog.Info("incoming request")
		err := c.Next()
		reqLog.Info("request completed", zap.Int("status", c.Response().StatusCode()))
		return err
	}
}
