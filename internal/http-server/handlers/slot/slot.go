package slot

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/models"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/api/response"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/logger/sl"
)

type Handler struct {
	log *slog.Logger
	slotService SlotService
}

type SlotService interface {
	ListSlots(
		ctx context.Context,
		roomID uuid.UUID,
		targetDate string,
	) ([]models.Slot, error)
}

func New(
	log *slog.Logger,
	slotService SlotService,
) *Handler {
	return &Handler{
		log: log,
		slotService: slotService,
	}
}

func (h *Handler) ListAvailableSlots() gin.HandlerFunc {
    const op = "handlers.slot.ListAvailableSlots"
    
    return func(c *gin.Context) {
        log := h.log.With(slog.String("op", op))

        roomIDStr := c.Param("roomId")
        roomID, err := uuid.Parse(roomIDStr)
        if err != nil {
            log.Error("invalid room_id format", sl.Err(err))
            response.Error(c, http.StatusBadRequest, response.CodeInvalidRequest, "invalid room ID format")
            return
        }

        targetDate := c.Query("date")
        if targetDate == "" {
            log.Error("missing date parameter")
            response.Error(c, http.StatusBadRequest, response.CodeInvalidRequest, "date parameter is required")
            return
        }

        if _, err := time.Parse("2006-01-02", targetDate); err != nil {
            log.Error("invalid date format", sl.Err(err))
            response.Error(c, http.StatusBadRequest, response.CodeInvalidRequest, "invalid date format, expected YYYY-MM-DD")
            return
        }

        slots, err := h.slotService.ListSlots(c.Request.Context(), roomID, targetDate)
        if err != nil {
			if errors.Is(err, domain.ErrRoomNotFound) {
				response.Error(c, http.StatusNotFound, response.CodeRoomNotFound, "room not found")
				return
			}
			log.Error("failed to get slots", sl.Err(err))
            response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
            return
        }

        c.JSON(http.StatusOK, gin.H{
            "slots": slots,
        })
    }
}