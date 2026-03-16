package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	app_http "go-fiber-clean/http"
	"go-fiber-clean/internal/bootstrap"
	"go-fiber-clean/pkg/logger"
	"go-fiber-clean/pkg/validator"

	"github.com/joho/godotenv"
)

func main() {
	// 1. load env PERTAMA
	godotenv.Load()

	// 2. init logger
	log := logger.New()

	// 3. init database
	database, err := bootstrap.NewDatabase(context.Background(), log)
	if err != nil {
		log.Panic(err.Error())
	}
	if database.Pool != nil {
		defer database.Pool.Close()
	}

	// 4. init DI
	v := validator.NewValidator()
	repos := bootstrap.NewRepositories(log, database.DBGetter)
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "dev-secret-change-in-production"
	}
	services := bootstrap.NewServices(log, database.Transactor, jwtSecret, repos)
	handlers := bootstrap.NewHandlers(log, v, services)

	// 5. init app
	app := app_http.New(log, v, handlers)

	// 7. start server
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		port := ":3000"
		if p := os.Getenv("PORT"); p != "" {
			port = ":" + p
		}
		if err := app.StartServer(port); err != nil {
			log.Panic(err.Error())
		}
	}()

	log.Info("Server ready...")
	<-stop

	// 8. graceful shutdown
	log.Info("Shutting down server...")
	_ = app.StopServer()
}
