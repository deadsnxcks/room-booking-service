package serviceslot

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/models"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/logger/sl"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/repository"
)

type SlotService struct {
	log *slog.Logger
	slotProvider SlotProvider
}

type SlotProvider interface {
	ListSlots(
		ctx context.Context,
		roomId uuid.UUID,
		targetDate string,
	) ([]models.Slot, error)
}

func New(
	log *slog.Logger,
	slotProvider SlotProvider,
) *SlotService {
	return &SlotService{
		log: log,
		slotProvider: slotProvider,
	}
}

func (s *SlotService) ListSlots(
	ctx context.Context,
	roomID uuid.UUID,
	targetDate string,
) ([]models.Slot, error) {
	const op = "services.slot.ListSlots"

	log := s.log.With(
		slog.String("op", op), 
		slog.String("roomId", roomID.String()),
	)

	log.Info("listing slots")

	slots, err := s.slotProvider.ListSlots(ctx, roomID, targetDate)
	if err != nil {
		if errors.Is(err, repository.ErrRoomNotFound) {
			log.Warn("room not found")
			return nil, fmt.Errorf("%s: %w", op, domain.ErrRoomNotFound)
		}

		log.Error("failed to list slots", sl.Err(err))
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	log.Info("listing successfully")

	return slots, nil
}