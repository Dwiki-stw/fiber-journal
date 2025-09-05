package middleware

import (
	"fiber-journal/helpers"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

func AuthMiddleWare(jwtKey []byte) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  fiber.StatusUnauthorized,
				"message": "missing or invalid token",
			})
		}
		token := strings.TrimPrefix(authHeader, "Bearer ")
		token = strings.TrimSpace(token)
		claims, err := helpers.ExtractToken(token, jwtKey)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  fiber.StatusUnauthorized,
				"message": err,
			})
		}

		now := time.Now()
		if claims.ExpiresAt != nil && claims.ExpiresAt.Before(now) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  fiber.StatusUnauthorized,
				"message": "token expired",
			})
		}
		if claims.NotBefore != nil && claims.NotBefore.After(now) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  fiber.StatusUnauthorized,
				"message": "token not yet valid",
			})
		}

		c.Locals("userID", claims.UserID)
		return c.Next()
	}
}
