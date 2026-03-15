package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	httpHandler "practice-5/internal/handler/http"
	"practice-5/internal/middleware"
	"practice-5/internal/repository"
	"practice-5/internal/repository/_postgres"
	"practice-5/internal/usecase"
	"practice-5/pkg/modules"
)

func Run() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg := modules.LoadAppConfig()

	dialect := _postgres.NewPGDialect(ctx, &cfg.Postgre)
	defer func() {
		if err := dialect.Close(); err != nil {
			log.Printf("database close error: %v", err)
		}
	}()

	repositories := repository.NewRepositories(dialect)
	usecases := usecase.NewUsecases(repositories)
	handler := httpHandler.NewHandler(usecases.Users)

	mux := http.NewServeMux()
	handler.Register(mux)

	server := &http.Server{
		Addr:              ":" + cfg.Server.Port,
		Handler:           middleware.Chain(mux, middleware.Logger),
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	log.Printf("server is running on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		panic(fmt.Errorf("failed to start server: %w", err))
	}
}
