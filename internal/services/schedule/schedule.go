package serviceschedule

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/models"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/logger/sl"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/repository"
)

type ScheduleService struct {
	log *slog.Logger
	scheduleSaver ScheduleSaver
	slotSaver SlotSaver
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

type SlotSaver interface {
	SaveSlots(ctx context.Context, slots []models.Slot) error
}

func New(
	log *slog.Logger,
	scheduleSaver ScheduleSaver,
	slotSaver SlotSaver,
) *ScheduleService {
	return &ScheduleService{
		log: log,
		scheduleSaver: scheduleSaver,
		slotSaver: slotSaver,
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

	log.Info("schedule creating successful")

	log.Info("generating slots for schedule")

	slots := generateSlotsForSchedule(roomID, schedule, 14)

	if len(slots) > 0 {
		err = s.slotSaver.SaveSlots(ctx, slots)
		if err != nil {
			log.Error("failed to batch insert slots", sl.Err(err))
			return models.Schedule{}, err
		}
	}

	log.Info("slots generation successful", slog.Int("slots_count", len(slots)))

	return schedule, nil
}

func generateSlotsForSchedule(roomID uuid.UUID, schedule models.Schedule, daysAhead int) []models.Slot {
    var slots []models.Slot
    
    now := time.Now().UTC()
    today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

    startT, _ := time.Parse("15:04", schedule.StartTime)
    endT, _ := time.Parse("15:04", schedule.EndTime)

    for i := 0; i < daysAhead; i++ {
        targetDate := today.AddDate(0, 0, i)
        
        apiDay := int(targetDate.Weekday())
        if apiDay == 0 {
            apiDay = 7
        }

        if !containsDay(schedule.DaysOfWeek, apiDay) {
            continue
        }

        slotStart := time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), startT.Hour(), startT.Minute(), 0, 0, time.UTC)
        dayEnd := time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), endT.Hour(), endT.Minute(), 0, 0, time.UTC)

        for {
            slotEnd := slotStart.Add(30 * time.Minute)

			if slotEnd.After(dayEnd) {
                break
            }

            slots = append(slots, models.Slot{
                ID:		uuid.New(),
                RoomID:	roomID,
                Start: 	slotStart,
                End:   	slotEnd,
            })

            slotStart = slotEnd
        }
    }

    return slots
}

func containsDay(days []int, target int) bool {
    for _, d := range days {
        if d == target {
            return true
        }
    }
    return false
}