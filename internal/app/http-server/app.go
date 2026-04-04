package httpserverapp

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/internships-backend/test-backend-deadsnxcks/internal/http-server/handlers/auth"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/http-server/handlers/booking"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/http-server/handlers/room"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/http-server/handlers/schedule"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/http-server/handlers/slot"
	mwAuth "github.com/internships-backend/test-backend-deadsnxcks/internal/http-server/middleware/auth"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/http-server/router"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/logger/sl"
)

type App struct {
	log    *slog.Logger
	server *http.Server 
	port   int
}

func New(
	log *slog.Logger,
	port int,
	authHandler *auth.Handler,
	jwtVerifier mwAuth.TokenVerifier,
	roomHandler *room.Handler,
	scheduleHandler *schedule.Handler,
	slotHandler *slot.Handler,
	bookingHandler *booking.Handler,
) *App {
	r := router.New(
		log, 
		authHandler, 
		jwtVerifier, 
		roomHandler,
		scheduleHandler,
		slotHandler,
		bookingHandler,
	)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: r,
	}

	return &App{
		log:    log,
		server: srv,
		port:   port,
	}
}

func (a *App) MustRun() {
	if err := a.Run(); err != nil {
		a.log.Error("failed to run HTTP server", sl.Err(err))
		panic(err)
	}
}

func (a *App) Run() error {
	const op = "httpserverapp.Run"

	a.log.Info("starting HTTP server", slog.Int("port", a.port))

	if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (a *App) Stop(ctx context.Context) error {
	const op = "httpserverapp.Stop"

	a.log.Info("stopping HTTP server", slog.Int("port", a.port))

	if err := a.server.Shutdown(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}