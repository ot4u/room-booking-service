package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"

	"github.com/avito-internships/test-backend-1-ot4u/internal/auth"
	"github.com/avito-internships/test-backend-1-ot4u/internal/conference"
	conferencemock "github.com/avito-internships/test-backend-1-ot4u/internal/conference/mock"
	"github.com/avito-internships/test-backend-1-ot4u/internal/config"
	"github.com/avito-internships/test-backend-1-ot4u/internal/database"
	"github.com/avito-internships/test-backend-1-ot4u/internal/handler"
	"github.com/avito-internships/test-backend-1-ot4u/internal/middleware"
	"github.com/avito-internships/test-backend-1-ot4u/internal/repository"
	"github.com/avito-internships/test-backend-1-ot4u/internal/service"
)

//	@title			Room Booking Service
//	@version		1.0
//	@description	Service for booking meeting rooms.
//	@BasePath		/
//	@schemes		http
//	@host			localhost:8080
//	@securityDefinitions.apikey	BearerAuth
//	@in				header
//	@name			Authorization
//	@description	JWT token with Bearer prefix.

func main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", "err", err)
		os.Exit(1)
	}

	logLevel := slog.LevelInfo
	if cfg.LogLevel == "debug" {
		logLevel = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel})))

	if err := database.Migrate(ctx, cfg.DatabaseURL); err != nil {
		slog.Error("migrate", "err", err)
		os.Exit(1)
	}

	pool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("db pool", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	jwtSvc := auth.NewJWT(cfg.JWTSecret, cfg.JWTTTL)
	var conf conference.Provider = &conferencemock.Provider{}
	repo := repository.New(pool)
	txManager := repository.NewTxManager(pool)
	svc := service.New(service.Dependencies{
		Users:      repo,
		Rooms:      repo,
		Schedules:  repo,
		Slots:      repo,
		Bookings:   repo,
		Sessions:   repo,
		Tx:         txManager,
		JWT:        jwtSvc,
		Config:     cfg,
		Conference: conf,
	})
	srv := handler.NewServer(handler.UseCases{
		Auth:      svc,
		Rooms:     svc,
		Schedules: svc,
		Slots:     svc,
		Bookings:  svc,
	})

	e := echo.New()
	e.HideBanner = true
	e.Use(echomw.Recover())
	e.Use(echomw.RequestID())
	e.Use(middleware.JWTAuth(jwtSvc, repo))
	handler.RegisterHandlers(e, srv)

	httpServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           e,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		slog.Info("http listen", "addr", cfg.HTTPAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("http server", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown", "err", err)
		os.Exit(1)
	}
	slog.Info("shutdown complete")
}
