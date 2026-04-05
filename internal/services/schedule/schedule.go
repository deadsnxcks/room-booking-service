package serviceschedule

import (
	"context"
	"errors"
	"fmt"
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
	scheduleProvider ScheduleProvider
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

type ScheduleProvider interface {
	ListAllSchedules(
		ctx context.Context,
	) ([]models.Schedule, error)
}

type SlotSaver interface {
	SaveSlots(ctx context.Context, slots []models.Slot) error
}

func New(
	log *slog.Logger,
	scheduleSaver ScheduleSaver,
	scheduleProvider ScheduleProvider,
	slotSaver SlotSaver,
) *ScheduleService {
	return &ScheduleService{
		log: log,
		scheduleSaver: scheduleSaver,
		scheduleProvider: scheduleProvider,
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
			return models.Schedule{}, fmt.Errorf("%s: %w", op, domain.ErrScheduleAlreadyExists)
		}
		if errors.Is(err, repository.ErrRoomNotFound) {
			log.Warn("room not found")
			return models.Schedule{}, fmt.Errorf("%s: %w", op, domain.ErrRoomNotFound)
		}

		log.Error("failed to create schedule", sl.Err(err))
		return models.Schedule{}, fmt.Errorf("%s: %w", op, err)
	}

	log.Info("schedule creating successful")

	log.Info("generating slots for schedule")

	slots := generateSlots(roomID, schedule, time.Now().UTC(), 14)

	if len(slots) > 0 {
		err = s.slotSaver.SaveSlots(ctx, slots)
		if err != nil {
			log.Error("failed to batch insert slots", sl.Err(err))
			return models.Schedule{}, fmt.Errorf("%s: %w", op, err)
		}
	}

	log.Info("slots generation successful", slog.Int("slots_count", len(slots)))

	return schedule, nil
}

func (s *ScheduleService) ExtendSchedules(ctx context.Context) error {
    const op = "services.schedule.ExtendSchedules"
    log := s.log.With(slog.String("op", op))

    log.Info("starting background worker to extend schedules")

    futureDate := time.Now().UTC().AddDate(0, 0, 14)
    
    schedules, err := s.scheduleProvider.ListAllSchedules(ctx)
    if err != nil {
        return fmt.Errorf("%s: %w", op, err)
    }

    for _, sch := range schedules {        
        slots := generateSlots(sch.RoomID, sch, futureDate, 1)

        if len(slots) > 0 {
			log.Info(
				"slots generated", 
				slog.String("room_id", sch.RoomID.String()),
				slog.Int("count", len(slots)),
			)
			
            err := s.slotSaver.SaveSlots(ctx, slots)
            if err != nil {
                log.Error("failed to insert slots for room", slog.String("roomId", sch.RoomID.String()), sl.Err(err))
                continue 
            }
        }
    }

    log.Info("background worker finished successfully")

    return nil
}

func generateSlots(
	roomID uuid.UUID, 
	schedule models.Schedule, 
	fromDate time.Time, 
	daysCount int,
) []models.Slot {
    var slots []models.Slot
    
    baseDate := time.Date(fromDate.Year(), fromDate.Month(), fromDate.Day(), 0, 0, 0, 0, time.UTC)

    startT := parseTimeRobust(schedule.StartTime)
    endT := parseTimeRobust(schedule.EndTime)

    for i := 0; i < daysCount; i++ {
        targetDate := baseDate.AddDate(0, 0, i)
        
        apiDay := int(targetDate.Weekday())
        if apiDay == 0 {
            apiDay = 7
        }

        if !containsDay(schedule.DaysOfWeek, apiDay) {
            continue
        }

        currentSlotStart := time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), startT.Hour(), startT.Minute(), 0, 0, time.UTC)
        dayEndLimit := time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), endT.Hour(), endT.Minute(), 0, 0, time.UTC)

        for {
            nextSlotEnd := currentSlotStart.Add(30 * time.Minute)

            if nextSlotEnd.After(dayEndLimit) {
                break
            }

            slots = append(slots, models.Slot{
                ID:     uuid.New(),
                RoomID: roomID,
                Start:  currentSlotStart,
                End:    nextSlotEnd,
            })

            currentSlotStart = nextSlotEnd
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

func parseTimeRobust(timeStr string) time.Time {
    if len(timeStr) >= 5 {
        timeStr = timeStr[:5]
    }
    
	t, _ := time.Parse("15:04", timeStr)
    return t
}