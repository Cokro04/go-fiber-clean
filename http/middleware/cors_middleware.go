package middleware

import "github.com/gofiber/fiber/v2"

// CORS — allow cross-origin requests (manual impl, Fiber v2 middleware/cors tidak tersedia)
func CORS() fiber.Handler {
	allowHeaders := "Origin, Content-Type, Accept, Authorization, X-Requested-With, X-Forwarded-For, X-Forwarded-Host, X-Forwarded-Proto, User-Agent, Pragma, Accept-Encoding, Accept-Language"
	allowMethods := "GET,POST,HEAD,PUT,DELETE,PATCH"

	return func(c *fiber.Ctx) error {
		c.Set("Access-Control-Allow-Origin", "*")
		c.Set("Access-Control-Allow-Headers", allowHeaders)
		c.Set("Access-Control-Allow-Methods", allowMethods)
		c.Set("Access-Control-Max-Age", "30")

		if c.Method() == fiber.MethodOptions {
			return c.SendStatus(fiber.StatusNoContent)
		}
		return c.Next()
	}
}
