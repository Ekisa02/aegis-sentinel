package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/your-org/aegis-sentinel/internal/config"
	"github.com/your-org/aegis-sentinel/internal/db"
	"github.com/your-org/aegis-sentinel/internal/repository"
	"github.com/your-org/aegis-sentinel/internal/services"
	thttp "github.com/your-org/aegis-sentinel/internal/transport/http"
	"github.com/your-org/aegis-sentinel/pkg/detector"
	"go.uber.org/zap"
)

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	cfg := config.Load()
	logger.Info("starting service", zap.String("app", cfg.AppName), zap.String("addr", cfg.HTTPAddr), zap.String("dialect", cfg.DBDialect))

	gormDB, err := db.Connect(cfg, logger)
	if err != nil {
		logger.Fatal("db connect failed", zap.Error(err))
	}

	eventRepo := repository.NewEventRepository(gormDB)
	alertRepo := repository.NewAlertRepository(gormDB)

	det := detector.NewAnomalyDetector(cfg.DetectorThreshold)
	ingestSvc := services.NewIngestService(eventRepo, alertRepo, det, logger)

	router := thttp.NewRouter(cfg, ingestSvc, eventRepo, alertRepo, logger)

	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: router}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("http server failed", zap.Error(err))
		}
	}()

	// graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	logger.Info("shutting down")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("server shutdown error", zap.Error(err))
	}

	sqlDB, err := gormDB.DB()
	if err == nil {
		_ = sqlDB.Close()
	}

	log.Println("bye")
}
