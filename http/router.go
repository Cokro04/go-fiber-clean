package http

import (
	"go-fiber-clean/http/middleware"
)

func (a *app) registerRoute() {
	a.app.Static("/uploads", "./uploads")

	api := a.app.Group("/api")
	authorize := middleware.Authorize

	// daftar route per domain — 1 baris per handler
	a.handlers.RegisterRoutes(api, authorize)
}
