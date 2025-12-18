package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/my-rentesy/geoip-service/internal/cache"
	"github.com/my-rentesy/geoip-service/internal/config"
	"github.com/my-rentesy/geoip-service/internal/geoip"
	"github.com/my-rentesy/geoip-service/internal/rest"
	"go.uber.org/zap"
)

func main() {
	// Загрузка конфигурации
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Инициализация логгера
	logger := initLogger(cfg.Log)
	defer logger.Sync()

	logger.Info("Starting GeoIP Service")

	// Инициализация MaxMind БД (опционально)
	var maxMindDB *geoip.MaxMindDB
	maxMindDB, err = geoip.NewMaxMindDB(cfg.MaxMind.CityDBPath, cfg.MaxMind.ASNDBPath)
	if err != nil {
		logger.Warn("Failed to open MaxMind database, service will work in limited mode", 
			zap.Error(err),
			zap.String("hint", "Download databases using: make download-db MAXMIND_LICENSE_KEY=your_key"))
		// Создаем заглушку для работы без БД
		maxMindDB = nil
	} else {
		defer maxMindDB.Close()
		logger.Info("MaxMind database loaded successfully")
	}

	// Инициализация Redis кеша (опционально)
	var redisCache *cache.Cache
	if cfg.Redis.Addr != "" {
		redisCache, err = cache.NewCache(
			cfg.Redis.Addr,
			cfg.Redis.Password,
			cfg.Redis.DB,
			cfg.Cache.TTLHours,
		)
		if err != nil {
			logger.Warn("Failed to connect to Redis, continuing without cache", zap.Error(err))
		} else {
			logger.Info("Redis cache connected successfully")
			defer redisCache.Close()
		}
	}

	// Создание сервиса геолокации
	if maxMindDB == nil {
		logger.Fatal("MaxMind database is required. Please download it using: make download-db MAXMIND_LICENSE_KEY=your_key")
	}
	geoService := geoip.NewService(maxMindDB)

	// Создание REST сервера (прямой REST без gRPC для упрощения)
	restServer := rest.NewServer(cfg.Server.HTTPPort, geoService, redisCache, logger)

	// Запуск сервера в горутине
	errChan := make(chan error, 1)

	go func() {
		if err := restServer.Start(); err != nil {
			errChan <- fmt.Errorf("REST server error: %w", err)
		}
	}()

	logger.Info("Server started",
		zap.Int("http_port", cfg.Server.HTTPPort),
	)

	// Graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errChan:
		logger.Fatal("Server error", zap.Error(err))
	case sig := <-sigChan:
		logger.Info("Received signal, shutting down gracefully", zap.String("signal", sig.String()))

		_, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		logger.Info("Shutdown complete")
	}
}

// initLogger инициализирует логгер
func initLogger(cfg config.LogConfig) *zap.Logger {
	var logger *zap.Logger
	var err error

	if cfg.Format == "json" {
		logger, err = zap.NewProduction()
	} else {
		logger, err = zap.NewDevelopment()
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}

	// Установка уровня логирования
	var level zap.AtomicLevel
	switch cfg.Level {
	case "debug":
		level = zap.NewAtomicLevelAt(zap.DebugLevel)
	case "info":
		level = zap.NewAtomicLevelAt(zap.InfoLevel)
	case "warn":
		level = zap.NewAtomicLevelAt(zap.WarnLevel)
	case "error":
		level = zap.NewAtomicLevelAt(zap.ErrorLevel)
	default:
		level = zap.NewAtomicLevelAt(zap.InfoLevel)
	}

	logger = logger.WithOptions(zap.IncreaseLevel(level))

	return logger
}

