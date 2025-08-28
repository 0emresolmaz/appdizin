package middleware

import (
	"context"

	"strings"

	"uygulamadizini/internal/app/ports"

	"github.com/gofiber/fiber/v2"
)

func AuthMiddleware(authService ports.IAuthService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"code":    fiber.StatusUnauthorized,
				"message": "missing authorization header",
			})
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		_, err := authService.VerifyToken(context.Background(), token)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"code":    fiber.StatusUnauthorized,
				"message": "invalid or expired token",
			})
		}

		return c.Next()
	}
}
