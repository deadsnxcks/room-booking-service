package app

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
    _ "github.com/golang-migrate/migrate/v4/source/file"
	httpserverapp "github.com/internships-backend/test-backend-deadsnxcks/internal/app/http-server"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/config"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/http-server/handlers/auth"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/jwt"
	serviceauth "github.com/internships-backend/test-backend-deadsnxcks/internal/services/auth"
)

type App struct {
	HTTPServer *httpserverapp.App
}

func New(
	log *slog.Logger,
	cfg *config.Config,
) *App {
	log.Info("running database migrations...")

	if err := runMigrations(log, cfg.Postgres.ConnectionURL()); err != nil {
        panic("failed to run migrations: " + err.Error())
    }

	jwtService := jwt.New([]byte(cfg.JWT.SecretKey), time.Duration(cfg.JWT.TokenTTL)*time.Second)

	authService := serviceauth.New(log, jwtService)

	authHandler := auth.New(log, authService)

	httpApp := httpserverapp.New(
		log,  
		cfg.HTTP.Port, 
		authHandler,
		jwtService,
	)

	return &App{
		HTTPServer: httpApp,
	}
}

func (a *App) Stop(ctx context.Context) error {
    if err := a.HTTPServer.Stop(ctx); err != nil {
        return err
    }
    
    return nil
}

func runMigrations(log *slog.Logger, dbURI string) error {
    m, err := migrate.New("file://migrations", dbURI)
    if err != nil {
        return err
    }
    defer m.Close()

    if err := m.Up(); err != nil {
        if errors.Is(err, migrate.ErrNoChange) {
            log.Info("no database changes to apply")
            return nil
        }
        return err
    }

	log.Info("database migrations applied successfully")
    return nil
}