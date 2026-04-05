package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/dto"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/models"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/api/response"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/logger/sl"
)

type Handler struct {
    log  *slog.Logger
    authService AuthService
}

type AuthService interface {
    DummyLogin(role string) (string, error)

    Register(
        ctx context.Context, 
        email, 
        password,
        role string,
    ) (models.User, error)

    Login(
        ctx context.Context, 
        email, 
        password string,
    ) (string, error)
}

func New(log *slog.Logger, auth AuthService) *Handler {
    return &Handler{
        log:  log,
        authService: auth,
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
		
        token, err := h.authService.DummyLogin(req.Role)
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

func (h *Handler) Register() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.RegisterRequest 
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, response.CodeInvalidRequest, "invalid request")
			return
		}

		user, err := h.authService.Register(c.Request.Context(), req.Email, req.Password, req.Role)
		if err != nil {
			if errors.Is(err, domain.ErrUserAlreadyExists) {
				response.Error(c, http.StatusBadRequest, response.CodeInvalidRequest, "user already exists")
				return
			}
			response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "internal error")
			return
		}

        userDTO := dto.User{
            ID: user.ID,
            Email: user.Email,
            Role: user.Role,
            CreatedAt: user.CreatedAt,
        }   

		c.JSON(http.StatusCreated, gin.H{
            "user": userDTO,
        })
	}
}

func (h *Handler) Login() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, response.CodeInvalidRequest, "invalid request")
			return
		}

		token, err := h.authService.Login(c.Request.Context(), req.Email, req.Password)
		if err != nil {
			response.Error(c, http.StatusUnauthorized, response.CodeUnauthorized, "invalid email or password")
			return
		}

		c.JSON(http.StatusOK, gin.H{"token": token})
	}
}