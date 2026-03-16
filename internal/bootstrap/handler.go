package bootstrap

import (
	roleHandler "go-fiber-clean/http/handler/role"
	userHandler "go-fiber-clean/http/handler/user"
	"go-fiber-clean/pkg/validator"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type Handlers struct {
	User *userHandler.Handler
	Role *roleHandler.Handler
}

func NewHandlers(log *zap.Logger, v validator.Validator, s *Services) *Handlers {
	return &Handlers{
		User: userHandler.NewHandler(log, v, s.User),
		Role: roleHandler.NewHandler(log, v, s.Role),
	}
}

// RegisterRoutes — implementasi http.Handlers interface (hindari import cycle)
func (h *Handlers) RegisterRoutes(api fiber.Router, authorize fiber.Handler) {
	h.User.RegisterRoute(api, authorize)
	h.Role.RegisterRoute(api, authorize)
}
