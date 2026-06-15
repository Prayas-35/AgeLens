package middleware

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/Prayas-35/AgeLens/internal/logger"
)

// RequestIDAndLoggerMiddleware injects a requestID header and logs the request duration using Zap
func RequestIDAndLoggerMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()

		// Get request ID from request header or generate a new one
		reqID := c.Get("X-Request-ID")
		if reqID == "" {
			reqID = uuid.New().String()
		}

		// Set the X-Request-ID in the response header
		c.Set("X-Request-ID", reqID)

		// Process request
		err := c.Next()

		// Log request information after completion
		duration := time.Since(start)
		status := c.Response().StatusCode()
		method := c.Method()
		path := c.Path()

		logger.Info("HTTP Request Completed",
			zap.String("request_id", reqID),
			zap.String("method", method),
			zap.String("path", path),
			zap.Int("status", status),
			zap.Duration("duration", duration),
		)

		return err
	}
}
