package http

import (
	"strings"

	"manggalakec/pkg/auth"

	"github.com/gofiber/fiber/v2"
)

func AdminAuth(jwtSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !strings.HasPrefix(c.Path(), "/api/admin") {
			return c.Next()
		}
		hdr := c.Get("Authorization")
		if hdr == "" || !strings.HasPrefix(hdr, "Bearer ") {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "missing token"})
		}
		token := strings.TrimPrefix(hdr, "Bearer ")
		claims, err := auth.ParseToken(jwtSecret, token)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid token"})
		}
		role, _ := claims["role"].(string)
		if role != "admin" {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "forbidden"})
		}
		return c.Next()
	}
}
