package role

import "github.com/gofiber/fiber/v2"

func (h *Handler) RegisterRoute(router fiber.Router, authorize fiber.Handler) {
	r := router.Group("/roles", authorize)
	r.Get("/", h.list)
	r.Get("/privileges", h.listPrivileges) // harus sebelum /:id
	r.Get("/:id", h.detail)
	r.Post("/", h.create)
	r.Put("/:id", h.update)
	r.Delete("/:id", h.delete)
}
