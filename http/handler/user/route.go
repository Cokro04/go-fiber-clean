package user

import "github.com/gofiber/fiber/v2"

func (h *Handler) RegisterRoute(router fiber.Router, authorize fiber.Handler) {
	// public routes
	router.Post("/auth/login", h.login)

	// protected routes
	r := router.Group("/user", authorize)
	r.Get("/", h.list)
	r.Get("/:id", h.detail)
	r.Post("/", h.create)
	r.Put("/:id", h.update)
	r.Delete("/:id", h.delete)
}
