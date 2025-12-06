package main

import (
	"context"
	"fmt"
	"os"

	"github.com/coder-pe/ecommerce/config"
	"github.com/coder-pe/ecommerce/pkg/database"
	"github.com/coder-pe/ecommerce/pkg/logger"
)

func main() {
	// Load configuration
	cfg, err := config.Load("config.yaml") // Provide config path
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	logConfig := logger.Config{
		Level:  cfg.App.LogLevel,
		Format: cfg.App.LogFormat,
		Output: cfg.App.LogOutput,
		Development: cfg.App.Environment == "development",
		AddCaller: cfg.App.Environment == "development",
	}

	log, err := logger.NewLogger(logConfig)
	if err != nil {
		// Si falla el logger, no hay forma de continuar
		panic(fmt.Sprintf("Logger not initialized: %v", err))
	}

	// Initialize database
	db, err := database.New(context.Background(), log, database.Config{
		Host:     cfg.Database.Host,
		Port:     cfg.Database.Port,
		User:     cfg.Database.User,
		Password: cfg.Database.Password,
		Database: cfg.Database.Database,
		SSLMode:  cfg.Database.SSLMode,
		MaxConnections: cfg.Database.MaxConnections,
		MaxIdleConns:   cfg.Database.MaxIdleConns,
		MaxLifetime:    cfg.Database.MaxLifetime,
		MaxIdleTime:    cfg.Database.MaxIdleTime,
	})

	if err != nil {
		log.Fatal("Database not initialized", logger.Error(err))
	}

	defer db.Close()

	log.Info("Database initialized")
}