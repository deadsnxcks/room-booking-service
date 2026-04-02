package app

import (
	"context"
	"log/slog"
	"time"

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