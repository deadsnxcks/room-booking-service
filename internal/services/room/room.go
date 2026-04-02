package serviceroom

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/models"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/logger/sl"
)

type RoomService struct {
	log *slog.Logger
	roomSaver RoomSaver
	roomProvider RoomProvider
}

type RoomSaver interface {
	CreateRoom(
		ctx context.Context,
		id uuid.UUID,
		name string,
		description *string,
		capacity *int,
	) (models.Room, error)
}

type RoomProvider interface {
	ListRooms(ctx context.Context) ([]models.Room, error)
}

func New(
	log *slog.Logger, 
	roomSaver RoomSaver,
	roomProvider RoomProvider,
) *RoomService {
	return &RoomService{
		log: log,
		roomSaver: roomSaver,
		roomProvider: roomProvider,
	}
}

func (s *RoomService) CreateRoom(
	ctx context.Context, 
	name string,
	description *string,
	capacity *int,
) (models.Room, error) {
	const op = "services.room.CreateRoom"
	
	log := s.log.With(slog.String("op", op))

	log.Info("creating room", slog.String("name", name))

	id := uuid.New()

	room, err := s.roomSaver.CreateRoom(ctx, id, name, description, capacity)
	if err != nil {
		log.Error("failed to create room", slog.String("name", name), sl.Err(err))
		return models.Room{}, fmt.Errorf("%s: %w", op, err)
	}

	return room, nil
}

func (s *RoomService) ListRooms(ctx context.Context) ([]models.Room, error) {
	const op = "services.room.ListRooms"
	
	log := s.log.With(slog.String("op", op))

	log.Info("listing rooms")

	rooms, err := s.roomProvider.ListRooms(ctx)
	if err != nil {
		log.Error("failed to list rooms", sl.Err(err))
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return rooms, nil
}