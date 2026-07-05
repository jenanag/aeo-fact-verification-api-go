package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "aeo-fact-verification-api-go/docs"
	"aeo-fact-verification-api-go/internal/api"
	"aeo-fact-verification-api-go/internal/config"
	"aeo-fact-verification-api-go/internal/provider"
	"aeo-fact-verification-api-go/internal/service"
)

// @title AEO Fact Verification API
// @version 1.0
// @description Stateless internal microservice for verifying one factual claim with an LLM provider.
// @BasePath /
func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.New(slog.NewJSONHandler(os.Stdout, nil)).Error("configuration invalid", "error", err.Error())
		os.Exit(1)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	validator, err := api.NewRequestValidator()
	if err != nil {
		logger.Error("validator initialization failed", "error", err.Error())
		os.Exit(1)
	}

	httpClient := &http.Client{}
	providerFactory := provider.NewFactory(httpClient)
	claimService := service.NewClaimVerifier(providerFactory, cfg.ProviderCallTimeout)
	handler := api.NewHandler(claimService, validator, logger, cfg.MaxRequestBodyBytes, providerFactory != nil)
	router := api.NewRouter(handler, logger)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
	}

	go func() {
		logger.Info("server starting", "port", cfg.Port, "app_env", cfg.AppEnv)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "error", err.Error())
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown failed", "error", err.Error())
		os.Exit(1)
	}
	logger.Info("server stopped")
}
