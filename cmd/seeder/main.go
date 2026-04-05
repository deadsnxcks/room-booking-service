package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/internships-backend/test-backend-deadsnxcks/internal/config"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/logger/sl"
)

func main() {

	cfg := config.MustLoad()

	log := sl.NewLogger(cfg.Env)

	log.Info("starting seeder...")
	
	dsn := cfg.Postgres.ConnectionURL()
	log.Info("connection to postgres: %s:%d\n", cfg.Postgres.Host, cfg.Postgres.Port)

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Error("connection failed", sl.Err(err))
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Error("ping failed", sl.Err(err))
	}
	log.Info("connection successfully")

	log.Info("creating user...")
	hash, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	realUserID := uuid.New()
	
	_, err = pool.Exec(ctx, `
		INSERT INTO users (id, email, password_hash, role) 
		VALUES ($1, 'user@test.com', $2, 'user') 
		ON CONFLICT (email) DO NOTHING
	`, realUserID, string(hash))
	
	if err != nil {
		log.Error("failed creating user", sl.Err(err))
	} else {
		log.Info("user is created: user@test.com / password123")
	}

	log.Info("creating rooms...")
	var roomsCreated int
	for i := 1; i <= 10; i++ {
		roomID := uuid.New()
		_, err = pool.Exec(ctx, `
			INSERT INTO rooms (id, name) 
			VALUES ($1, $2)
			ON CONFLICT DO NOTHING
		`, roomID, fmt.Sprintf("Переговорка %d", i))
		
		if err != nil {
			log.Error("failed creating rooms", sl.Err(err))
		} else {
			roomsCreated++
		}
	}

	log.Info("DB is full", slog.Int("rooms created", roomsCreated))
	os.Exit(0)
}