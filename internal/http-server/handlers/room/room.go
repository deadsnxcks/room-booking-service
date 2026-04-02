package room

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/dto"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/models"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/api/response"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/logger/sl"
)

type Handler struct {
	log *slog.Logger
	roomService RoomService
}

type RoomService interface {
	CreateRoom(
		ctx context.Context,
		name string,
		description *string,
		capacity *int,
	) (models.Room, error)
	ListRooms(ctx context.Context) ([]models.Room, error)
}

func New(
	log *slog.Logger, 
	roomService RoomService,
) *Handler {
	return &Handler{
		log: log,
		roomService: roomService,
	}
}

func (h *Handler) CreateRoom() gin.HandlerFunc {
	const op = "handlers.room.CreateRoom"
	log := h.log.With(slog.String("op", op))
	
	return func(c *gin.Context) {
		var req dto.CreateRoomRequest

		if err := c.ShouldBindJSON(&req); err != nil {
			log.Error("failed to bind request", sl.Err(err))
			response.Error(c, http.StatusBadRequest, response.CodeInvalidRequest, "invalid request body")
			return
		}

		log.Info("creating room", slog.String("name", req.Name))

		room, err := h.roomService.CreateRoom(c.Request.Context(), req.Name, req.Description, req.Capacity)
		if err != nil {
			log.Error("failed to create room", slog.String("name", req.Name), sl.Err(err))
			response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"room": room,
		})
	}
}

func (h *Handler) ListRooms() gin.HandlerFunc {
	const op = "handlers.room.ListRooms"
	log := h.log.With(slog.String("op", op))
	
	return func(c *gin.Context) {
		log.Info("listing rooms")

		rooms, err := h.roomService.ListRooms(c.Request.Context())
		if err != nil {
			log.Error("failed to list rooms", sl.Err(err))
			response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"rooms": rooms,
		})
	}
}