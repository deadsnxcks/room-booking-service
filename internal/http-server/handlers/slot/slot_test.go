package slot

import (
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

type MockSlotService struct {
	ListSlotsFunc func(ctx context.Context, roomID uuid.UUID, targetDate string) ([]models.Slot, error)
}

func (m *MockSlotService) ListSlots(ctx context.Context, roomID uuid.UUID, targetDate string) ([]models.Slot, error) {
	return m.ListSlotsFunc(ctx, roomID, targetDate)
}

func TestHandler_ListAvailableSlots(t *testing.T) {
	gin.SetMode(gin.TestMode)
	silentLogger := slog.New(slog.NewTextHandler(io.Discard, nil))

	testRoomID := uuid.New()
	validDate := "2026-04-10"

	tests := []struct {
		name           string
		roomIDURL      string
		queryDate      string
		mockService    func() ([]models.Slot, error)
		expectedStatus int
	}{
		{
			name:      "Успех: Получение списка слотов",
			roomIDURL: testRoomID.String(),
			queryDate: "date=" + validDate,
			mockService: func() ([]models.Slot, error) {
				return []models.Slot{{ID: uuid.New(), RoomID: testRoomID}}, nil
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Ошибка: Неверный формат UUID в URL",
			roomIDURL:      "not-a-uuid",
			queryDate:      "date=" + validDate,
			mockService:    nil,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Ошибка: Отсутствует параметр date",
			roomIDURL:      testRoomID.String(),
			queryDate:      "",
			mockService:    nil,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Ошибка: Неверный формат даты",
			roomIDURL:      testRoomID.String(),
			queryDate:      "date=10-04-2026",
			mockService:    nil,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "Ошибка: Комната не найдена (404)",
			roomIDURL: testRoomID.String(),
			queryDate: "date=" + validDate,
			mockService: func() ([]models.Slot, error) {
				return nil, domain.ErrRoomNotFound
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:      "Ошибка: Внутренняя ошибка сервиса (500)",
			roomIDURL: testRoomID.String(),
			queryDate: "date=" + validDate,
			mockService: func() ([]models.Slot, error) {
				return nil, errors.New("something went wrong")
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := &MockSlotService{}
			if tt.mockService != nil {
				mockSvc.ListSlotsFunc = func(ctx context.Context, roomID uuid.UUID, targetDate string) ([]models.Slot, error) {
					return tt.mockService()
				}
			}

			h := New(silentLogger, mockSvc)
			router := gin.New()
			router.GET("/rooms/:roomId/slots", h.ListAvailableSlots())

			url := "/rooms/" + tt.roomIDURL + "/slots"
			if tt.queryDate != "" {
				url += "?" + tt.queryDate
			}

			req, err := http.NewRequest(http.MethodGet, url, nil)
			require.NoError(t, err)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}