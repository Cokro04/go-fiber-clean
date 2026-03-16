package http

import (
	"go-fiber-clean/http/middleware"
	"go-fiber-clean/pkg/response"
	"go-fiber-clean/pkg/validator"

	"github.com/goccy/go-json"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"go.uber.org/zap"
)

// Handlers — interface untuk inject handler ke app (hindari import cycle bootstrap ↔ http)
type Handlers interface {
	RegisterRoutes(api fiber.Router, authorize fiber.Handler)
}

type App interface {
	StartServer(port ...string) error
	StopServer() error
}

type app struct {
	app       *fiber.App
	log       *zap.Logger
	validator validator.Validator
	handlers  Handlers
}

func New(
	log *zap.Logger,
	validator validator.Validator,
	handlers Handlers,
) App {
	ap := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		JSONEncoder:           json.Marshal,
		JSONDecoder:           json.Unmarshal,
		ErrorHandler:          response.DefaultErrorHandler,
		BodyLimit:             50 * 1024 * 1024,
	})

	app := &app{
		app:       ap,
		log:       log,
		validator: validator,
		handlers:  handlers,
	}

	app.registerMiddleware()
	app.registerRoute()

	return app
}

func (a *app) StartServer(port ...string) error {
	if len(port) > 0 {
		return a.app.Listen(port[0])
	}
	return a.app.Listen(":3000")
}

func (a *app) StopServer() error {
	return a.app.Shutdown()
}

func (a *app) registerMiddleware() {
	a.app.Use(recover.New())
	a.app.Use(middleware.CORS())
	a.app.Use(middleware.Logger(a.log))
}
