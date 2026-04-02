package serviceschedule

import (
	"context"
	"errors"
	"log/slog"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/models"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/logger/sl"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/repository"
)

type ScheduleService struct {
	log *slog.Logger
	scheduleSaver ScheduleSaver
}

type ScheduleSaver interface {
	CreateSchedule(
		ctx context.Context,
		id uuid.UUID,
		roomID uuid.UUID,
		daysOfWeek []int,
		startTime string,
		endTime string,
	) (models.Schedule, error)
}

func New(
	log *slog.Logger,
	scheduleSaver ScheduleSaver,
) *ScheduleService {
	return &ScheduleService{
		log: log,
		scheduleSaver: scheduleSaver,
	}
}

func (s *ScheduleService) CreateSchedule(
	ctx context.Context,
	id uuid.UUID,
	roomID uuid.UUID,
	daysOfWeek []int,
	startTime string,
	endTime string,
) (models.Schedule, error) {
	const op = "serviceschedule.ScheduleService.CreateSchedule"

	log := s.log.With(
		slog.String("op", op),
		slog.String("schedule_id", id.String()),
		slog.String("room_id", roomID.String()),
	)

	log.Info("creating schedule")

	schedule, err := s.scheduleSaver.CreateSchedule(ctx, id, roomID, daysOfWeek, startTime, endTime)
	if err != nil {
		if errors.Is(err, repository.ErrScheduleAlreadyExists) {
			log.Warn("schedule already exists")
			return models.Schedule{}, domain.ErrScheduleAlreadyExists
		}
		if errors.Is(err, repository.ErrRoomNotFound) {
			log.Warn("room not found")
			return models.Schedule{}, domain.ErrRoomNotFound
		}

		log.Error("failed to create schedule", sl.Err(err))
		return models.Schedule{}, err
	}

	return schedule, nil
}