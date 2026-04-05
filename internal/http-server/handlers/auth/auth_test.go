package auth

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/models"
)

type MockAuthService struct {
	DummyLoginFunc func(role string) (string, error)
	RegisterFunc   func(ctx context.Context, email, password, role string) (models.User, error)
	LoginFunc      func(ctx context.Context, email, password string) (string, error)
}

func (m *MockAuthService) DummyLogin(r string) (string, error) {
	return m.DummyLoginFunc(r)
}

func (m *MockAuthService) Register(ctx context.Context, e, p, r string) (models.User, error) {
	return m.RegisterFunc(ctx, e, p, r)
}
func (m *MockAuthService) Login(ctx context.Context, e, p string) (string, error) {
	return m.LoginFunc(ctx, e, p)
}

func TestHandler_Register(t *testing.T) {
	gin.SetMode(gin.TestMode)
	silentLogger := slog.New(slog.NewTextHandler(io.Discard, nil))
	testID := uuid.New()

	tests := []struct {
		name         string
		body         string
		mockSrv      func() (models.User, error)
		expectedCode int
	}{
		{
			name: "Успешная регистрация (Admin)",
			body: `{"email": "admin@test.com", "password": "password123", "role": "admin"}`,
			mockSrv: func() (models.User, error) {
				return models.User{ID: testID, Email: "admin@test.com", Role: "admin"}, nil
			},
			expectedCode: http.StatusCreated,
		},
		{
			name: "Ошибка: Пользователь уже существует (400 по ТЗ)",
			body: `{"email": "exists@test.com", "password": "password123", "role": "user"}`,
			mockSrv: func() (models.User, error) {
				return models.User{}, domain.ErrUserAlreadyExists
			},
			expectedCode: http.StatusBadRequest,
		},
		{
			name:         "Ошибка: Кривой JSON",
			body:         `{"email": "bad-json"`,
			mockSrv:      nil,
			expectedCode: http.StatusBadRequest,
		},
		{
			name: "Ошибка: Внутренняя ошибка сервера (500)",
			body: `{"email": "fail@test.com", "password": "password123", "role": "user"}`,
			mockSrv: func() (models.User, error) {
				return models.User{}, errors.New("db crash")
			},
			expectedCode: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &MockAuthService{}
			if tt.mockSrv != nil {
				svc.RegisterFunc = func(ctx context.Context, email, password, role string) (models.User, error) {
					return tt.mockSrv()
				}
			}

			h := New(silentLogger, svc)
			r := gin.New()
			r.POST("/register", h.Register())

			req, _ := http.NewRequest(http.MethodPost, "/register", bytes.NewBufferString(tt.body))
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedCode, w.Code)
		})
	}
}

func TestHandler_Login(t *testing.T) {
	gin.SetMode(gin.TestMode)
	silentLogger := slog.New(slog.NewTextHandler(io.Discard, nil))

	tests := []struct {
		name         string
		body         string
		mockSrv      func() (string, error)
		expectedCode int
	}{
		{
			name: "Успешный вход",
			body: `{"email": "user@test.com", "password": "correct-password"}`,
			mockSrv: func() (string, error) {
				return "jwt-token-example", nil
			},
			expectedCode: http.StatusOK,
		},
		{
			name: "Ошибка: Неверные учетные данные (401)",
			body: `{"email": "user@test.com", "password": "wrong-password"}`,
			mockSrv: func() (string, error) {
				return "", domain.ErrInvalidCredentials
			},
			expectedCode: http.StatusUnauthorized,
		},
		{
			name:         "Ошибка: Пустое тело запроса",
			body:         `{}`,
			mockSrv:      nil,
			expectedCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &MockAuthService{}
			if tt.mockSrv != nil {
				svc.LoginFunc = func(ctx context.Context, email, password string) (string, error) {
					return tt.mockSrv()
				}
			}

			h := New(silentLogger, svc)
			r := gin.New()
			r.POST("/login", h.Login())

			req, _ := http.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(tt.body))
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedCode, w.Code)
		})
	}
}
