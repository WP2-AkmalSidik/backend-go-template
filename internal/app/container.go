package app

import (
	"fmt"
	"net/http"

	"go-enterprise-template/internal/delivery/http/handler"
	"go-enterprise-template/internal/delivery/http/middleware"
	"go-enterprise-template/internal/delivery/http/router"
	"go-enterprise-template/internal/infrastructure/postgres"
	"go-enterprise-template/internal/usecase"
	"go-enterprise-template/pkg/config"
	"go-enterprise-template/pkg/logger"
)

type Container struct {
	Config     *config.Config
	Logger     *logger.Logger
	Postgres   *postgres.Postgres
	HTTPServer *http.Server
}

func New() (*Container, error) {
	// 1. Init Config
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	// 2. Init Logger
	log := logger.New()

	// 3. Init Infrastructure (Database)
	pg, err := postgres.New(cfg, log)
	if err != nil {
		return nil, fmt.Errorf("failed to init postgres: %w", err)
	}

	// 4. Init Repositories
	userRepo := postgres.NewUserRepository(pg)

	// 5. Init Usecases
	userUC := usecase.NewUserUsecase(userRepo)

	// 6. Init Handlers
	userHandler := handler.NewUserHandler(userUC, log)

	// 7. Init Middleware
	mw := middleware.New(log)

	// 8. Init Router
	r := router.New(userHandler, mw)

	// 9. Init Server
	srv := &http.Server{
		Addr:    ":" + cfg.App.Port,
		Handler: r,
	}

	return &Container{
		Config:     cfg,
		Logger:     log,
		Postgres:   pg,
		HTTPServer: srv,
	}, nil
}

func (c *Container) Close() {
	if c.Postgres != nil {
		c.Postgres.Close()
	}
}
