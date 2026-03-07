package app

import (
	"cbt_apep/internal/config"
	"cbt_apep/internal/db"
	"cbt_apep/internal/http/router"
	"cbt_apep/internal/logger"

	"github.com/labstack/echo/v4"
)

type App struct {
	Config *config.Config
	DB     *db.Client
	Echo   *echo.Echo
	Logger *logger.Logger
}

func New(cfg *config.Config) (*App, error) {
	appLogger := logger.New(cfg.App.Name, cfg.App.Env)
	database, err := db.New(cfg, appLogger)
	if err != nil {
		return nil, err
	}
	e := router.New(cfg, appLogger, database)

	return &App{
		Config: cfg,
		DB:     database,
		Echo:   e,
		Logger: appLogger,
	}, nil
}
