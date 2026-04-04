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
	"github.com/internships-backend/test-backend-deadsnxcks/internal/clients/conference"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/config"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/http-server/handlers/auth"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/http-server/handlers/booking"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/http-server/handlers/room"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/http-server/handlers/schedule"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/http-server/handlers/slot"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/jwt"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/repository/postgresql"
	serviceauth "github.com/internships-backend/test-backend-deadsnxcks/internal/services/auth"
	servicebooking "github.com/internships-backend/test-backend-deadsnxcks/internal/services/booking"
	serviceroom "github.com/internships-backend/test-backend-deadsnxcks/internal/services/room"
	serviceschedule "github.com/internships-backend/test-backend-deadsnxcks/internal/services/schedule"
	serviceslot "github.com/internships-backend/test-backend-deadsnxcks/internal/services/slot"
)

type App struct {
	HTTPServer *httpserverapp.App
	db         *postgresql.Repository
}

func New(
	log *slog.Logger,
	cfg *config.Config,
) *App {
	log.Info("running database migrations...")

	if err := runMigrations(log, cfg.Postgres.ConnectionURL()); err != nil {
        panic("failed to run migrations: " + err.Error())
    }

	dialCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repository, err := postgresql.New(dialCtx, cfg.Postgres.ConnectionURL())
	if err != nil {
		panic("failed to connect to database: " + err.Error())
	}

	jwtService := jwt.New([]byte(cfg.JWT.SecretKey), time.Duration(cfg.JWT.TokenTTL)*time.Second)

	conferenceClient := conference.New(20)

	authService := serviceauth.New(log, jwtService)
	roomService := serviceroom.New(log, repository, repository)
	scheduleService := serviceschedule.New(log, repository, repository)
	slotService := serviceslot.New(log, repository)
	bookingService := servicebooking.New(log, repository, repository, repository, conferenceClient)

	authHandler := auth.New(log, authService)
	roomHandler := room.New(log, roomService)
	scheduleHandler := schedule.New(log, scheduleService)
	slotHandler := slot.New(log, slotService)
	bookingHandler := booking.New(log, bookingService)

	httpApp := httpserverapp.New(
		log,  
		cfg.HTTP.Port, 
		authHandler,
		jwtService,
		roomHandler,
		scheduleHandler,
		slotHandler,
		bookingHandler,
	)

	return &App{
		HTTPServer: httpApp,
		db:         repository,
	}
}

func (a *App) Stop(ctx context.Context) error {
    if err := a.HTTPServer.Stop(ctx); err != nil {
        return err
    }

	a.db.Close()
    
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