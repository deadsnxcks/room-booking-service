package auth

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/dto"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/api/response"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/logger/sl"
)

type Handler struct {
    log  *slog.Logger
    auth Auth
}

type Auth interface {
    DummyLogin(role string) (string, error)
}

func New(log *slog.Logger, auth Auth) *Handler {
    return &Handler{
        log:  log,
        auth: auth,
    }
}

func (h *Handler) DummyLogin() gin.HandlerFunc {
    const op = "handlers.auth.DummyLogin"
    log := h.log.With(slog.String("op", op))
    
    return func(c *gin.Context) {
        var req dto.DummyLoginRequest
        
        if err := c.ShouldBindJSON(&req); err != nil {
            log.Error("failed to bind request", sl.Err(err))
            response.Error(c, http.StatusBadRequest, response.CodeInvalidRequest, "invalid request body")
            return
        }

		log.Info("attempting dummy login", slog.String("role", req.Role))
		
        token, err := h.auth.DummyLogin(req.Role)
        if err != nil {
            log.Error("failed to login", sl.Err(err))
            
            if errors.Is(err, domain.ErrInvalidRole) {
                response.Error(c, http.StatusBadRequest, response.CodeInvalidRequest, "role must be 'admin' or 'user'")
                return
            }
            
            response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
            return
        }

        c.JSON(http.StatusOK, gin.H{"token": token})
    }
}