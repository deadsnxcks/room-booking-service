package app

import (
	"context"
	"log/slog"

	httpserverapp "github.com/internships-backend/test-backend-deadsnxcks/internal/app/http-server"
)

type App struct {
	HTTPServer *httpserverapp.App
}

func New(
	log *slog.Logger,
	httpPort int,
) *App {
	httpApp := httpserverapp.New(
		log,  
		httpPort, 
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