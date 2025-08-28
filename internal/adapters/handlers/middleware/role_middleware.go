package middleware

import (
	"context"

	"strings"

	"uygulamadizini/internal/app/ports"

	"github.com/gofiber/fiber/v2"
)

func RoleMiddleware(authService ports.IAuthService, requiredRole string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"code":    fiber.StatusUnauthorized,
				"message": "missing authorization header",
			})
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		idToken, err := authService.VerifyToken(context.Background(), token)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"code":    fiber.StatusUnauthorized,
				"message": "invalid or expired token",
			})
		}

		var claims map[string]interface{}
		if err := idToken.Claims(&claims); err != nil {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"code":    fiber.StatusForbidden,
				"message": "could not parse token claims",
			})
		}

		// Realm roles
		roles := []string{}
		if resourceAccess, ok := claims["resource_access"].(map[string]interface{}); ok {
			if clientAccess, ok := resourceAccess["uygulama-dizini"].(map[string]interface{}); ok {
				if rls, ok := clientAccess["roles"].([]interface{}); ok {
					for _, role := range rls {
						roles = append(roles, role.(string))
					}
				}
			}
		}
		// Role kontrolü
		hasRole := false
		for _, r := range roles {
			if r == requiredRole {
				hasRole = true
				break
			}
		}

		if !hasRole {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"code":    fiber.StatusForbidden,
				"message": "insufficient permissions",
			})
		}

		return c.Next()
	}
}
