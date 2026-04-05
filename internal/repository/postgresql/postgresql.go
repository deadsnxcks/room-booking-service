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

func (r *Repository) SaveSlots(ctx context.Context, slots []models.Slot) error {
    const op = "repository.postgresql.SaveSlots"

    if len(slots) == 0 {
        return nil
    }

    ids := make([]uuid.UUID, len(slots))
    roomIDs := make([]uuid.UUID, len(slots))
    startTimes := make([]time.Time, len(slots))
    endTimes := make([]time.Time, len(slots))

    for i, s := range slots {
        ids[i] = s.ID
        roomIDs[i] = s.RoomID
        startTimes[i] = s.Start
        endTimes[i] = s.End
    }

    query := `
        INSERT INTO slots (id, room_id, start_time, end_time)
        SELECT * FROM UNNEST($1::uuid[], $2::uuid[], $3::timestamptz[], $4::timestamptz[])
        ON CONFLICT (room_id, start_time) DO NOTHING;
    `

    _, err := r.pool.Exec(ctx, query, ids, roomIDs, startTimes, endTimes)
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

func (r *Repository) SaveBooking(
    ctx context.Context,
    id uuid.UUID,
    slotID uuid.UUID,
    userID uuid.UUID,
    confLink string,
) (models.Booking, error) {
    const op = "repository.postgresql.CreateBooking"

    var booking models.Booking

    err := r.pool.QueryRow(ctx, `
        INSERT INTO bookings (id, slot_id, user_id, status, conference_link)
        VALUES ($1, $2, $3, 'active', $4)
        RETURNING id, slot_id, user_id, status, conference_link, created_at
    `, id, slotID, userID, confLink).Scan(
        &booking.ID,
        &booking.SlotID,
        &booking.UserID,
        &booking.Status,
        &booking.ConferenceLink,
        &booking.CreatedAt,
    )

    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) {
            if pgErr.Code == "23505" {
                return models.Booking{}, fmt.Errorf("%s: %w", op, repository.ErrSlotAlreadyBooked)
            }
            if pgErr.Code == "23503" {
                return models.Booking{}, fmt.Errorf("%s: %w", op, repository.ErrInvalidSlotOrUser)
            }
        }
        return models.Booking{}, fmt.Errorf("%s: %w", op, err)
    }

    booking.CreatedAt = booking.CreatedAt.UTC()

    return booking, nil
}

func (r *Repository) GetSlotByID(
	ctx context.Context, 
	id uuid.UUID,
) (models.Slot, error) {
    const op = "repository.postgresql.GetSlotByID"

    var slot models.Slot

    err := r.pool.QueryRow(ctx, `
        SELECT id, room_id, start_time, end_time
        FROM slots 
        WHERE id = $1
    `, id).Scan(
        &slot.ID,
        &slot.RoomID,
        &slot.Start,
        &slot.End,
    )

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return models.Slot{}, fmt.Errorf("%s: %w", op, repository.ErrSlotNotFound)
        }
        return models.Slot{}, fmt.Errorf("%s: %w", op, err)
    }

    slot.Start = slot.Start.UTC()
    slot.End = slot.End.UTC()

    return slot, nil
}

func (r *Repository) ListAllBookings(
	ctx context.Context, 
	limit, 
	offset int,
) ([]models.Booking, int, error) {
    const op = "repository.postgresql.ListAllBookings"

    var total int
    err := r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM bookings").Scan(&total)
    if err != nil {
        return nil, 0, fmt.Errorf("%s: %w", op, err)
    }

    rows, err := r.pool.Query(ctx, `
        SELECT id, slot_id, user_id, status, conference_link, created_at
        FROM bookings
        ORDER BY created_at DESC
        LIMIT $1 OFFSET $2
    `, limit, offset)

    if err != nil {
        return nil, 0, fmt.Errorf("%s: %w", op, err)
    }
    defer rows.Close()

    bookings := make([]models.Booking, 0, limit)
    for rows.Next() {
        var b models.Booking
        if err := rows.Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt); err != nil {
            return nil, 0, fmt.Errorf("%s: %w", op, err)
        }
        b.CreatedAt = b.CreatedAt.UTC()
        bookings = append(bookings, b)
    }

    return bookings, total, nil
}

func (r *Repository) ListBookingsByUserID(
    ctx context.Context,
    userID uuid.UUID,
) ([]models.Booking, error) {
    const op = "repository.postgresql.ListBookingsByUserID"

    timeNow := time.Now().UTC()

    rows, err := r.pool.Query(ctx, `
        SELECT b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at
        FROM bookings b
        INNER JOIN slots s ON s.id = b.slot_id 
        WHERE s.start_time >= $1
          AND b.user_id = $2
        ORDER BY b.created_at DESC
    `, timeNow, userID)
    
    if err != nil {
        return nil, fmt.Errorf("%s: %w", op, err)
    }
    defer rows.Close()

    bookings := make([]models.Booking, 0)
    
    for rows.Next() {
        var b models.Booking
        if err := rows.Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt); err != nil {
            return nil, fmt.Errorf("%s: %w", op, err)
        }
        b.CreatedAt = b.CreatedAt.UTC()
        bookings = append(bookings, b)
    }

    if err := rows.Err(); err != nil {
        return nil, fmt.Errorf("%s: %w", op, err)
    }

    return bookings, nil
}

func (r *Repository) GetBookingByID(
	ctx context.Context, 
	id uuid.UUID,
) (models.Booking, error) {
    const op = "repository.postgresql.GetBookingByID"
    var b models.Booking

    err := r.pool.QueryRow(ctx, `
        SELECT id, slot_id, user_id, status, conference_link, created_at
        FROM bookings 
        WHERE id = $1
    `, id).Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt)

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return models.Booking{}, fmt.Errorf("%s: %w", op, repository.ErrBookingNotFound)
        }
        return models.Booking{}, fmt.Errorf("%s: %w", op, err)
    }

    b.CreatedAt = b.CreatedAt.UTC()
    return b, nil
}

func (r *Repository) UpdateBookingStatus(
	ctx context.Context,
	id uuid.UUID,
	status string,
) error {
    const op = "repository.postgresql.UpdateBookingStatus"
    
    _, err := r.pool.Exec(ctx, "UPDATE bookings SET status = $1 WHERE id = $2", status, id)
    if err != nil {
        return fmt.Errorf("%s: %w", op, err)
    }

    return nil
}

func (r *Repository) ListAllSchedules(
	ctx context.Context,
) ([]models.Schedule, error) {
    const op = "repository.postgresql.ListAllSchedules"

    rows, err := r.pool.Query(ctx, `
        SELECT id, room_id, days_of_week, start_time, end_time 
        FROM schedules
    `)
    if err != nil {
        return nil, fmt.Errorf("%s: %w", op, err)
    }
    defer rows.Close()

    var schedules []models.Schedule
    for rows.Next() {
        var s models.Schedule
        if err := rows.Scan(&s.ID, &s.RoomID, &s.DaysOfWeek, &s.StartTime, &s.EndTime); err != nil {
            return nil, fmt.Errorf("%s: %w", op, err)
        }
        schedules = append(schedules, s)
    }

    return schedules, rows.Err()
}

func (r *Repository) SaveUser(
    ctx context.Context,
    id uuid.UUID,
    email string,
    passHash string,
    role string,
) (models.User, error) {
    const op = "repository.postgresql.SaveUser"

    var user models.User

    err := r.pool.QueryRow(ctx, `
        INSERT INTO users (id, email, password_hash, role)
        VALUES ($1, $2, $3, $4)
        RETURNING id, email, role, created_at
    `, id, email, passHash, role).Scan(
        &user.ID,
        &user.Email,
        &user.Role,
        &user.CreatedAt,
    )

    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) {
            if pgErr.Code == "23505" {
                return models.User{}, fmt.Errorf("%s: %w", op, repository.ErrUserAlreadyExists)
            }
        }

        return models.User{}, fmt.Errorf("%s: %w", op, err)
    }

    user.CreatedAt = user.CreatedAt.UTC()

    return user, nil
}

func (r *Repository) GetUserByEmail(
    ctx context.Context,
    email string,
) (models.User, error) {
    const op = "repository.postgresql.GetUserByEmail"

    var user models.User
    err := r.pool.QueryRow(ctx, `
        SELECT id, email, password_hash, role, created_at 
        FROM users 
        WHERE email = $1
    `, email).Scan(
        &user.ID,
        &user.Email,
        &user.PassHash,
        &user.Role,
        &user.CreatedAt,
    )

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return models.User{}, fmt.Errorf("%s: %w", op, repository.ErrUserNotFound)
        }
        return models.User{}, fmt.Errorf("%s: %w", op, err)
    }

    return user, nil
}