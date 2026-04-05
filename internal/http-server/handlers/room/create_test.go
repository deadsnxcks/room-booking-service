package room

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
	"github.com/stretchr/testify/require"

	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/models"
)

type MockRoomService struct {
	CreateRoomFunc func(ctx context.Context, name string, description *string, capacity *int) (models.Room, error)
	ListRoomsFunc  func(ctx context.Context) ([]models.Room, error)
}

func (m *MockRoomService) CreateRoom(ctx context.Context, name string, description *string, capacity *int) (models.Room, error) {
	return m.CreateRoomFunc(ctx, name, description, capacity)
}

func (m *MockRoomService) ListRooms(ctx context.Context) ([]models.Room, error) {
	return m.ListRoomsFunc(ctx)
}

func TestHandler_CreateRoom(t *testing.T) {
	gin.SetMode(gin.TestMode)
	silentLogger := slog.New(slog.NewTextHandler(io.Discard, nil))

	tests := []struct {
		name         string
		requestBody  string
		mockService  func() (models.Room, error)
		expectedCode int
		expectedBody string
	}{
		{
			name:        "Успешное создание",
			requestBody: `{"name": "Saturn", "capacity": 10}`,
			mockService: func() (models.Room, error) {
				return models.Room{ID: uuid.New(), Name: "Saturn"}, nil
			},
			expectedCode: http.StatusCreated,
			expectedBody: `{"room": {"id": "<здесь будет игнорироваться точное совпадение ID>", "name": "Saturn", "capacity": null, "description": null}}`,
		},
		{
			name:         "Ошибка: Невалидный JSON (Bad Request)",
			requestBody:  `{"name": }`,
			mockService:  nil,          
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"error":{"code":"INVALID_REQUEST","message":"invalid request body"}}`,
		},
		{
			name:        "Ошибка: Упал сервис (Internal Error)",
			requestBody: `{"name": "Mars"}`,
			mockService: func() (models.Room, error) {
				return models.Room{}, errors.New("db timeout")
			},
			expectedCode: http.StatusInternalServerError,
			expectedBody: `{"error":{"code":"INTERNAL_ERROR","message":"internal server error"}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := &MockRoomService{}
			if tt.mockService != nil {
				mockSvc.CreateRoomFunc = func(ctx context.Context, name string, description *string, capacity *int) (models.Room, error) {
					return tt.mockService()
				}
			}

			h := New(silentLogger, mockSvc)

			router := gin.New()
			router.POST("/rooms/create", h.CreateRoom())

			req, err := http.NewRequest(http.MethodPost, "/rooms/create", bytes.NewBufferString(tt.requestBody))
			require.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedCode, w.Code)

			if tt.expectedCode == http.StatusCreated {
				assert.Contains(t, w.Body.String(), `"name":"Saturn"`)
			} else {
				assert.JSONEq(t, tt.expectedBody, w.Body.String())
			}
		})
	}
}