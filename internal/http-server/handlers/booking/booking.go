package booking

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/dto"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/models"
	mwAuth "github.com/internships-backend/test-backend-deadsnxcks/internal/http-server/middleware/auth"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/api/response"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/logger/sl"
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

	ListAllBookings(
		ctx context.Context, 
		page, pageSize int,
	) ([]models.Booking, models.Pagination, error)

	ListMyBookings(
		ctx context.Context, 
		userID uuid.UUID,
	) ([]models.Booking, error)

	CancelBooking(
		ctx context.Context, 
		bookingID uuid.UUID, 
		userID uuid.UUID,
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

func (h *Handler) ListAllBookings() gin.HandlerFunc {
    const op = "handlers.booking.ListAllBookings"

	log := h.log.With(slog.String("op", op))

    return func(c *gin.Context) {
        page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
		if err != nil {
			log.Error("invalid page param", sl.Err(err))
			response.Error(c, http.StatusBadRequest, response.CodeInvalidRequest, "invalid page param")
			return 
		}

        pageSize, err := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
		if err != nil {
			log.Error("invalid pageSize param", sl.Err(err))
			response.Error(c, http.StatusBadRequest, response.CodeInvalidRequest, "invalid pageSize param")
			return 
		}

        if page < 1 {
            log.Error("page out of bounds")
            response.Error(c, http.StatusBadRequest, response.CodeInvalidRequest, "page must be greater than or equal to 1")
            return
        }
        if pageSize > 100 {
            log.Error("pageSize out of bounds")
            response.Error(c, http.StatusBadRequest, response.CodeInvalidRequest, "pageSize must be between 1 and 100")
            return
        }

        bookings, pagination, err := h.bookingService.ListAllBookings(c.Request.Context(), page, pageSize)
        if err != nil {
            log.Error("failed to list bookings", sl.Err(err))
            response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "internal error")
            return
        }

        c.JSON(http.StatusOK, gin.H{
            "bookings":   bookings,
            "pagination": pagination,
        })
    }
}

func (h *Handler) ListMyBookings() gin.HandlerFunc {
    const op = "handlers.booking.ListMyBookings"

    return func(c *gin.Context) {
        log := h.log.With(slog.String("op", op))

        userID, err := mwAuth.GetUserID(c)
        if err != nil {
            log.Error("failed to get user id from context", sl.Err(err))
            response.Error(c, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
            return
        }

        bookings, err := h.bookingService.ListMyBookings(c.Request.Context(), userID)
        if err != nil {
            log.Error("failed to get my bookings", sl.Err(err))
            response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "internal error")
            return
        }

        c.JSON(http.StatusOK, gin.H{
            "bookings": bookings,
        })
    }
}

func (h *Handler) CancelBooking() gin.HandlerFunc {
    const op = "handlers.booking.CancelBooking"

    return func(c *gin.Context) {
        log := h.log.With(slog.String("op", op))

        userID, err := mwAuth.GetUserID(c)
        if err != nil {
            response.Error(c, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
            return
        }

        bookingIDStr := c.Param("bookingId")
        bookingID, err := uuid.Parse(bookingIDStr)
        if err != nil {
            log.Error("invalid booking_id format", sl.Err(err))
            response.Error(c, http.StatusBadRequest, response.CodeInvalidRequest, "invalid booking ID format")
            return
        }

        booking, err := h.bookingService.CancelBooking(c.Request.Context(), bookingID, userID)
        if err != nil {
            switch {
            case errors.Is(err, domain.ErrBookingNotFound):
                response.Error(c, http.StatusNotFound, response.CodeNotFound, "booking not found")
            case errors.Is(err, domain.ErrAnotherUser):
                response.Error(c, http.StatusForbidden, response.CodeForbidden, "cannot cancel another user's booking")
            default:
                log.Error("failed to cancel booking", sl.Err(err))
                response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "internal error")
            }
            return
        }

        c.JSON(http.StatusOK, gin.H{
            "booking": booking,
        })
    }
}