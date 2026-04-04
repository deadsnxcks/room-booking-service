package schedule

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/dto"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/models"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/api/response"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/logger/sl"
)

type Handler struct {
	log *slog.Logger
	scheduleService ScheduleService
}

type ScheduleService interface {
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
	scheduleService ScheduleService,
) *Handler {
	return &Handler{
		log: log,
		scheduleService: scheduleService,
	}
}

func (h *Handler) CreateSchedule() gin.HandlerFunc {
	const op = "handlers.schedule.CreateSchedule"

	log := h.log.With(slog.String("op", op))

	return func(c *gin.Context) {
		var req dto.CreateScheduleRequest
		
		roomIDStr := c.Param("roomId")
        roomID, err := uuid.Parse(roomIDStr)
        if err != nil {
            log.Error("invalid room_id format", sl.Err(err))
            response.Error(c, http.StatusBadRequest, response.CodeInvalidRequest, "invalid room ID format")
            return
        }

		if err := c.ShouldBindJSON(&req); err != nil {
			log.Error("failed to bind request", sl.Err(err))
			response.Error(c, http.StatusBadRequest, response.CodeInvalidRequest, "invalid request body")
			return
		}

		schedule, err := h.scheduleService.CreateSchedule(
			c.Request.Context(), 
			uuid.New(), 
			roomID, 
			req.DaysOfWeek, 
			req.StartTime, 
			req.EndTime,
		)
		
		if err != nil {
			if errors.Is(err, domain.ErrScheduleAlreadyExists) {
				log.Warn("schedule already exists", slog.String("room_id", roomID.String()))
				response.Error(c, http.StatusConflict, response.CodeScheduleExists, "schedule already exists")
				return
			}
			if errors.Is(err, domain.ErrRoomNotFound) {
				log.Warn("room not found", slog.String("room_id", roomID.String()))
				response.Error(c, http.StatusNotFound, response.CodeRoomNotFound, "room not found")
				return
			}

			log.Error("failed to create schedule", sl.Err(err))
			response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"schedule": schedule,
		})
	}
}