package main

import (
	"context"
	"log/slog"
	"os"

	"go-batch/internal/api"
	"go-batch/internal/clients"
	"go-batch/internal/config"
	"go-batch/internal/db"
	"go-batch/internal/storage"
	"go-batch/internal/worker"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := config.LoadConfig()

	dbConn, err := db.InitDB(cfg.DBDSN)
	if err != nil {
		slog.Error("failed to connect database", "error", err)
		os.Exit(1)
	}

	var uploader storage.FileUploader
	if cfg.ContaboKey != "" && cfg.ContaboSecret != "" {
		slog.Info("Initializing Contabo Uploader")
		u, err := storage.NewContaboUploader(
			context.Background(),
			cfg.ContaboEndpoint,
			cfg.ContaboRegion,
			cfg.ContaboKey,
			cfg.ContaboSecret,
			cfg.ContaboBucket,
		)
		if err != nil {
			slog.Error("failed to initialize Contabo uploader", "error", err)
			os.Exit(1)
		}
		uploader = u
	} else {
		slog.Info("Using Memory Uploader (mock) due to missing credentials")
		uploader = &storage.MemoryUploader{}
	}

	extClient := clients.NewMockAPIClient(cfg.ValidationAPI, cfg.TransferAPI)

	pool := worker.NewPool(dbConn, extClient, 5)
	pool.Start(context.Background())

	router := api.SetupRouter(dbConn, uploader)
	slog.Info("Server starting", "port", cfg.AppPort)
	if err := router.Run(":" + cfg.AppPort); err != nil {
		slog.Error("failed to start server", "error", err)
	}
}
