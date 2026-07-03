package main

import (
	"context"
	"log/slog"
	"os"

	"go.mod/internal/config"
	"go.mod/internal/database"
	"go.mod/internal/model"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load()
	if err != nil {
		logger.Error("load config", "error", err)
		os.Exit(1)
	}

	db, err := database.Open(context.Background(), cfg)
	if err != nil {
		logger.Error("connect database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := db.Gorm.AutoMigrate(
		&model.User{},
		&model.Role{},
	); err != nil {
		logger.Error("migrate database", "error", err)
		os.Exit(1)
	}
	logger.Info("migration completed")
}
