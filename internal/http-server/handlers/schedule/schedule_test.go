package schedule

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

	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/models"
)

type MockScheduleService struct {
	CreateScheduleFunc func(ctx context.Context, id, roomID uuid.UUID, daysOfWeek []int, startTime, endTime string) (models.Schedule, error)
}

func (m *MockScheduleService) CreateSchedule(ctx context.Context, id, roomID uuid.UUID, daysOfWeek []int, startTime, endTime string) (models.Schedule, error) {
	return m.CreateScheduleFunc(ctx, id, roomID, daysOfWeek, startTime, endTime)
}

func TestHandler_CreateSchedule(t *testing.T) {
	gin.SetMode(gin.TestMode)
	silentLogger := slog.New(slog.NewTextHandler(io.Discard, nil))

	testRoomID := uuid.New()
	testScheduleID := uuid.New()

	tests := []struct {
		name         string
		roomIDParam  string
		requestBody  string
		mockService  func() (models.Schedule, error)
		expectedCode int
	}{
		{
			name:        "Сцена 1: Успешное создание расписания (Хэппи-энд)",
			roomIDParam: testRoomID.String(),
			requestBody: `{"daysOfWeek": [1, 3, 5], "startTime": "10:00", "endTime": "18:00"}`,
			mockService: func() (models.Schedule, error) {
				return models.Schedule{
					ID:         testScheduleID.String(),
					RoomID:     testRoomID,
					DaysOfWeek: []int{1, 3, 5},
					StartTime:  "10:00",
					EndTime:    "18:00",
				}, nil
			},
			expectedCode: http.StatusCreated,
		},
		{
			name:         "Сцена 2: Ошибка в URL (Кривой UUID комнаты)",
			roomIDParam:  "i-am-not-a-uuid",
			requestBody:  `{"daysOfWeek": [1, 3, 5]}`,
			mockService:  nil,
			expectedCode: http.StatusBadRequest,
		},
		{
			name:         "Сцена 3: Ошибка в JSON (Сломанное тело)",
			roomIDParam:  testRoomID.String(),
			requestBody:  `{"daysOfWeek": "это-должен-быть-массив-а-не-строка"}`,
			mockService:  nil, 
			expectedCode: http.StatusBadRequest,
		},
		{
			name:        "Сцена 4: Расписание уже существует (Конфликт)",
			roomIDParam: testRoomID.String(),
			requestBody: `{"daysOfWeek": [1, 3, 5], "startTime": "10:00", "endTime": "18:00"}`,
			mockService: func() (models.Schedule, error) {
				return models.Schedule{}, domain.ErrScheduleAlreadyExists
			},
			expectedCode: http.StatusConflict,
		},
		{
			name:        "Сцена 5: Комната не найдена в базе (404)",
			roomIDParam: testRoomID.String(),
			requestBody: `{"daysOfWeek": [1, 3, 5], "startTime": "10:00", "endTime": "18:00"}`,
			mockService: func() (models.Schedule, error) {
				return models.Schedule{}, domain.ErrRoomNotFound
			},
			expectedCode: http.StatusNotFound,
		},
		{
			name:        "Сцена 6: Внезапное падение базы данных (500)",
			roomIDParam: testRoomID.String(),
			requestBody: `{"daysOfWeek": [1, 3, 5], "startTime": "10:00", "endTime": "18:00"}`,
			mockService: func() (models.Schedule, error) {
				return models.Schedule{}, errors.New("unexpected database crash")
			},
			expectedCode: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := &MockScheduleService{}
			if tt.mockService != nil {
				mockSvc.CreateScheduleFunc = func(ctx context.Context, id, roomID uuid.UUID, daysOfWeek []int, startTime, endTime string) (models.Schedule, error) {
					assert.Equal(t, testRoomID, roomID, "Хендлер передал неверный ID комнаты")
					return tt.mockService()
				}
			}

			h := New(silentLogger, mockSvc)

			router := gin.New()
			router.POST("/rooms/:roomId/schedule", h.CreateSchedule())

			url := "/rooms/" + tt.roomIDParam + "/schedule"
			req, err := http.NewRequest(http.MethodPost, url, bytes.NewBufferString(tt.requestBody))
			require.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedCode, w.Code)
		})
	}
}