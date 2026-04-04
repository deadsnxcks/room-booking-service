package booking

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
	mwAuth "github.com/internships-backend/test-backend-deadsnxcks/internal/http-server/middleware/auth"
)

type Handler struct {
	log *slog.Logger
	bookingService BookingService
}

type BookingService interface {
	CreateBooking(
		ctx context.Context,
		slotID uuid.UUID,
		userID uuid.UUID,
		createConfLink bool,
	) (models.Booking, error)
}

func New(
	log *slog.Logger,
	bookingService BookingService,
) *Handler {
	return &Handler{
		log: log, 
		bookingService: bookingService,
	}
}

func (h *Handler) CreateBooking() gin.HandlerFunc {
    const op = "handlers.booking.CreateBooking"

	log := h.log.With(slog.String("op", op))

    return func(c *gin.Context) {
    
        userID, err := mwAuth.GetUserID(c)
        if err != nil {
            log.Error("failed to get user id from context", sl.Err(err))
            response.Error(c, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
            return
        }

        var req dto.CreateBookingRequest
        if err := c.ShouldBindJSON(&req); err != nil {
            log.Error("failed to bind request", sl.Err(err))
            response.Error(c, http.StatusBadRequest, response.CodeInvalidRequest, "invalid request body")
            return
        }

        booking, err := h.bookingService.CreateBooking(
			c.Request.Context(), 
			req.SlotID, 
			userID, 
			req.CreateConferenceLink,
		)

        if err != nil {
            switch {
            case errors.Is(err, domain.ErrSlotInPast):
                log.Warn("attempt to book slot in the past")
                response.Error(c, http.StatusBadRequest, response.CodeInvalidRequest, "cannot book a slot in the past")
            
            case errors.Is(err, domain.ErrSlotNotFound):
                log.Warn("slot not found")
                response.Error(c, http.StatusNotFound, response.CodeSlotNotFound, "slot not found")
            
            case errors.Is(err, domain.ErrSlotAlreadyBooked):
                log.Warn("slot is already booked")
                response.Error(c, http.StatusConflict, response.CodeSlotAlreadyBooked, "slot is already booked")
            
            case errors.Is(err, domain.ErrConferenceServiceUnavailable):
                log.Error("conference service unavailable")
                response.Error(c, http.StatusBadGateway, response.CodeInternalError, "failed to generate conference link")

            default:
                log.Error("failed to create booking", sl.Err(err))
                response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
            }
            return
        }

        c.JSON(http.StatusCreated, gin.H{
            "booking": booking,
        })
    }
}