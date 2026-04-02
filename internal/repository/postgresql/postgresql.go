package postgresql

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(
	ctx context.Context,
	postgresURI string,
) (*Repository, error) {
	const op = "repository.postgresql.New"

	pool, err := pgxpool.New(ctx, postgresURI)

	if err != nil {
		return nil, fmt.Errorf("%s: failed connection %w", op, err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("%s: ping failed %w", op, err)
	}

	return &Repository{pool: pool}, nil
}

func (r *Repository) Close() {
	r.pool.Close()
}

func (r *Repository) CreateRoom(
	ctx context.Context, 
	id uuid.UUID,
	name string,
	description *string,
	capacity *int,
) (models.Room, error) {
	const op = "repository.postgresql.CreateRoom"

	var room models.Room

	err := r.pool.QueryRow(ctx, `
		INSERT INTO rooms (id, name, description, capacity, created_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, description, capacity, created_at
	`, id, name, description, capacity, time.Now().UTC()).Scan(
		&room.ID,
		&room.Name,
		&room.Description,
		&room.Capacity,
		&room.CreatedAt,
	)
	room.CreatedAt = room.CreatedAt.UTC()

	if err != nil {
		return models.Room{}, fmt.Errorf("%s: %w", op, err)
	}

	return room, nil
}

func (r *Repository) ListRooms(
	ctx context.Context,
) ([]models.Room, error) {
	const op = "repository.postgresql.ListRooms"

	rows, err := r.pool.Query(ctx, `
		SELECT id, name, description, capacity, created_at
		FROM rooms
		ORDER BY created_at DESC
	`)

	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	defer rows.Close()

	var rooms []models.Room

	for rows.Next() {
		var room models.Room

		if err := rows.Scan(
			&room.ID,
			&room.Name,
			&room.Description,
			&room.Capacity,
			&room.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		room.CreatedAt = room.CreatedAt.UTC()
		
		rooms = append(rooms, room)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return rooms, nil
}