package middleware

import "github.com/gofiber/fiber/v2"

func RequireAuth(role string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// TODO: implement JWT parsing and role check
		// for now allow (development)
		return c.Next()
	}
}
