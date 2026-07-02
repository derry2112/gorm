package main

import (
	"context"
	"log/slog"
	"os"

	"go.mod/internal/config"
	"go.mod/internal/database"
	"go.mod/internal/handler"
	"go.mod/internal/repository"
	"go.mod/internal/routes"
	"go.mod/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("load configuration failed", "error", err)
		os.Exit(1)
	}

	db, err := database.Open(context.Background(), cfg)
	if err != nil {
		logger.Error("connect database failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	userRepository := repository.NewUserRepository(db.Gorm)
	userService := service.NewUserService(userRepository)
	userHandler := handler.NewUserHandler(userService)

	router := routes.New(routes.Handlers{
		User: userHandler,
	})

	logger.Info("server started", "address", cfg.HTTPAddress)

	if err := router.Run(cfg.HTTPAddress); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
