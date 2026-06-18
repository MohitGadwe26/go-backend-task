package middleware

import (
	"time"
	"yourproject/internal/logger"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func RequestLogger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Inject Request ID
		reqID := uuid.New().String()
		c.Set("X-Request-ID", reqID)

		err := c.Next()

		duration := time.Since(start)
		logger.Log.Info("Request handled",
			zap.String("request_id", reqID),
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", c.Response().StatusCode()),
			zap.Duration("duration", duration),
		)

		return err
	}
}
