package postgresql

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/models"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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

func (r *Repository) CreateSchedule(
    ctx context.Context,
    id uuid.UUID,
    roomID uuid.UUID,
    daysOfWeek []int,
    startTime string,
    endTime string,
) (models.Schedule, error) {
    const op = "repository.postgresql.CreateSchedule"

    var schedule models.Schedule

    err := r.pool.QueryRow(ctx, `
        INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING id, room_id, days_of_week, start_time, end_time
    `, id, roomID, daysOfWeek, startTime, endTime).Scan(
        &schedule.ID,
        &schedule.RoomID,
        &schedule.DaysOfWeek,
        &schedule.StartTime,
        &schedule.EndTime,
    )

    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) {
            if pgErr.Code == "23505" {
                return models.Schedule{}, fmt.Errorf("%s: %w", op, repository.ErrScheduleAlreadyExists)
            }

			if pgErr.Code == "23503" {
                return models.Schedule{}, fmt.Errorf("%s: %w", op, repository.ErrRoomNotFound)
            }
        }
        return models.Schedule{}, fmt.Errorf("%s: %w", op, err)
    }

    schedule.StartTime = schedule.StartTime[:5]
    schedule.EndTime = schedule.EndTime[:5]

    return schedule, nil
}

func (r *Repository) SaveSlots(
	ctx context.Context, 
	slots []models.Slot,
) error {
    const op = "repository.postgresql.SaveSlots"

    rows := make([][]interface{}, 0, len(slots))
    for _, s := range slots {
        rows = append(rows, []interface{}{s.ID, s.RoomID, s.Start, s.End})
    }

    _, err := r.pool.CopyFrom(
        ctx,
        pgx.Identifier{"slots"},
        []string{"id", "room_id", "start_time", "end_time"},
        pgx.CopyFromRows(rows),
    )

    if err != nil {
        return fmt.Errorf("%s: %w", op, err)
    }

    return nil
}

func (r *Repository) ListSlots(
	ctx context.Context,
	roomId uuid.UUID,
	targetDate string,
) ([]models.Slot, error) {
	const op = "repositoty.postgresql.ListSlots"

	var roomExists bool
    err := r.pool.QueryRow(ctx, `
        SELECT EXISTS(SELECT 1 FROM rooms WHERE id = $1)
    `, roomId).Scan(&roomExists)

    if err != nil {
        return nil, fmt.Errorf("%s: %w", op, err)
    }

    if !roomExists {
        return nil, fmt.Errorf("%s: %w", op, repository.ErrRoomNotFound)
    }

	rows, err := r.pool.Query(ctx, `
		SELECT s.id, s.room_id, s.start_time, s.end_time
		FROM slots s
		LEFT JOIN bookings b ON s.id = b.slot_id AND b.status = 'active'
		WHERE s.room_id = $1 
			AND DATE(s.start_time) = $2
			AND b.id IS NULL
		ORDER BY s.start_time ASC;
	`, roomId, targetDate)

	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	defer rows.Close()

	slots := make([]models.Slot, 0)

	for rows.Next() {
		var slot models.Slot

		if err := rows.Scan(
			&slot.ID,
			&slot.RoomID,
			&slot.Start,
			&slot.End,
		); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		slot.Start = slot.Start.UTC()
		slot.End   = slot.End.UTC()

		slots = append(slots, slot)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return slots, nil
}