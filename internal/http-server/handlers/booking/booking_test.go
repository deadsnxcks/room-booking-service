package booking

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

type MockBookingService struct {
	CreateBookingFunc   func(ctx context.Context, slotID, userID uuid.UUID, createConfLink bool) (models.Booking, error)
	ListAllBookingsFunc func(ctx context.Context, page, pageSize int) ([]models.Booking, models.Pagination, error)
	ListMyBookingsFunc  func(ctx context.Context, userID uuid.UUID) ([]models.Booking, error)
	CancelBookingFunc   func(ctx context.Context, bookingID, userID uuid.UUID) (models.Booking, error)
}

func (m *MockBookingService) CreateBooking(ctx context.Context, slotID, userID uuid.UUID, createConfLink bool) (models.Booking, error) {
	return m.CreateBookingFunc(ctx, slotID, userID, createConfLink)
}
func (m *MockBookingService) ListAllBookings(ctx context.Context, page, pageSize int) ([]models.Booking, models.Pagination, error) {
	return m.ListAllBookingsFunc(ctx, page, pageSize)
}
func (m *MockBookingService) ListMyBookings(ctx context.Context, userID uuid.UUID) ([]models.Booking, error) {
	return m.ListMyBookingsFunc(ctx, userID)
}
func (m *MockBookingService) CancelBooking(ctx context.Context, bookingID, userID uuid.UUID) (models.Booking, error) {
	return m.CancelBookingFunc(ctx, bookingID, userID)
}

func mockAuthMiddleware(userID uuid.UUID) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("user_id", userID) 
		c.Next()
	}
}

func TestHandler_CreateBooking(t *testing.T) {
	gin.SetMode(gin.TestMode)
	silentLogger := slog.New(slog.NewTextHandler(io.Discard, nil))

	testUserID := uuid.New()
	testSlotID := uuid.New()

	tests := []struct {
		name         string
		requestBody  string
		mockService  func() (models.Booking, error)
		expectedCode int
	}{
		{
			name:        "Успешное бронирование",
			requestBody: `{"slotId": "` + testSlotID.String() + `", "createConferenceLink": true}`,
			mockService: func() (models.Booking, error) {
				return models.Booking{ID: uuid.New(), SlotID: testSlotID, UserID: testUserID}, nil
			},
			expectedCode: http.StatusCreated,
		},
		{
			name:         "Ошибка: Невалидный JSON",
			requestBody:  `{"slotId": "not-a-uuid"`,
			mockService:  nil,
			expectedCode: http.StatusBadRequest,
		},
		{
			name:        "Ошибка: Слот в прошлом (400)",
			requestBody: `{"slotId": "` + testSlotID.String() + `"}`,
			mockService: func() (models.Booking, error) {
				return models.Booking{}, domain.ErrSlotInPast
			},
			expectedCode: http.StatusBadRequest,
		},
		{
			name:        "Ошибка: Слот уже занят (409)",
			requestBody: `{"slotId": "` + testSlotID.String() + `"}`,
			mockService: func() (models.Booking, error) {
				return models.Booking{}, domain.ErrSlotAlreadyBooked
			},
			expectedCode: http.StatusConflict,
		},
		{
			name:        "Ошибка: Упал зум (502)",
			requestBody: `{"slotId": "` + testSlotID.String() + `"}`,
			mockService: func() (models.Booking, error) {
				return models.Booking{}, domain.ErrConferenceServiceUnavailable
			},
			expectedCode: http.StatusBadGateway,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := &MockBookingService{}
			if tt.mockService != nil {
				mockSvc.CreateBookingFunc = func(ctx context.Context, slotID, userID uuid.UUID, createConfLink bool) (models.Booking, error) {
					return tt.mockService()
				}
			}

			h := New(silentLogger, mockSvc)

			router := gin.New()
			router.POST("/bookings/create", mockAuthMiddleware(testUserID), h.CreateBooking())

			req, err := http.NewRequest(http.MethodPost, "/bookings/create", bytes.NewBufferString(tt.requestBody))
			require.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedCode, w.Code)
		})
	}
}

func TestHandler_CancelBooking(t *testing.T) {
	gin.SetMode(gin.TestMode)
	silentLogger := slog.New(slog.NewTextHandler(io.Discard, nil))

	testUserID := uuid.New()
	testBookingID := uuid.New()

	tests := []struct {
		name         string
		bookingIDURL string
		mockService  func() (models.Booking, error)
		expectedCode int
	}{
		{
			name:         "Успешная отмена",
			bookingIDURL: testBookingID.String(),
			mockService: func() (models.Booking, error) {
				return models.Booking{ID: testBookingID, Status: "cancelled"}, nil
			},
			expectedCode: http.StatusOK,
		},
		{
			name:         "Ошибка: Кривой UUID в URL",
			bookingIDURL: "invalid-uuid-string",
			mockService:  nil,
			expectedCode: http.StatusBadRequest,
		},
		{
			name:         "Ошибка: Попытка отменить чужую бронь (403)",
			bookingIDURL: testBookingID.String(),
			mockService: func() (models.Booking, error) {
				return models.Booking{}, domain.ErrAnotherUser
			},
			expectedCode: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := &MockBookingService{}
			if tt.mockService != nil {
				mockSvc.CancelBookingFunc = func(ctx context.Context, bookingID, userID uuid.UUID) (models.Booking, error) {
					return tt.mockService()
				}
			}

			h := New(silentLogger, mockSvc)

			router := gin.New()
			router.POST("/bookings/:bookingId/cancel", mockAuthMiddleware(testUserID), h.CancelBooking())

			req, _ := http.NewRequest(http.MethodPost, "/bookings/"+tt.bookingIDURL+"/cancel", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedCode, w.Code)
		})
	}
}

func TestHandler_ListAllBookings(t *testing.T) {
	gin.SetMode(gin.TestMode)
	silentLogger := slog.New(slog.NewTextHandler(io.Discard, nil))

	tests := []struct {
		name         string
		queryParams  string
		mockService  func() ([]models.Booking, models.Pagination, error)
		expectedCode int
	}{
		{
			name:        "Успешное получение списка (дефолтные параметры)",
			queryParams: "",
			mockService: func() ([]models.Booking, models.Pagination, error) {
				return []models.Booking{}, models.Pagination{Total: 0}, nil
			},
			expectedCode: http.StatusOK,
		},
		{
			name:         "Ошибка: Невалидный формат page",
			queryParams:  "?page=abc",
			mockService:  nil,
			expectedCode: http.StatusBadRequest,
		},
		{
			name:         "Ошибка: page меньше 1",
			queryParams:  "?page=0",
			mockService:  nil,
			expectedCode: http.StatusBadRequest,
		},
		{
			name:         "Ошибка: pageSize больше 100",
			queryParams:  "?pageSize=101",
			mockService:  nil,
			expectedCode: http.StatusBadRequest,
		},
		{
			name:        "Ошибка: Сервис вернул ошибку",
			queryParams: "?page=1&pageSize=10",
			mockService: func() ([]models.Booking, models.Pagination, error) {
				return nil, models.Pagination{}, errors.New("db error")
			},
			expectedCode: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := &MockBookingService{}
			if tt.mockService != nil {
				mockSvc.ListAllBookingsFunc = func(ctx context.Context, page, pageSize int) ([]models.Booking, models.Pagination, error) {
					return tt.mockService()
				}
			}

			h := New(silentLogger, mockSvc)
			router := gin.New()
			router.GET("/bookings/list", h.ListAllBookings())

			req, _ := http.NewRequest(http.MethodGet, "/bookings/list"+tt.queryParams, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedCode, w.Code)
		})
	}
}

func TestHandler_ListMyBookings(t *testing.T) {
	gin.SetMode(gin.TestMode)
	silentLogger := slog.New(slog.NewTextHandler(io.Discard, nil))
	testUserID := uuid.New()

	tests := []struct {
		name         string
		withAuth     bool
		mockService  func() ([]models.Booking, error)
		expectedCode int
	}{
		{
			name:     "Успешное получение моих броней",
			withAuth: true,
			mockService: func() ([]models.Booking, error) {
				return []models.Booking{{ID: uuid.New(), UserID: testUserID}}, nil
			},
			expectedCode: http.StatusOK,
		},
		{
			name:     "Ошибка: Сервис упал",
			withAuth: true,
			mockService: func() ([]models.Booking, error) {
				return nil, errors.New("error")
			},
			expectedCode: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := &MockBookingService{}
			if tt.mockService != nil {
				mockSvc.ListMyBookingsFunc = func(ctx context.Context, userID uuid.UUID) ([]models.Booking, error) {
					return tt.mockService()
				}
			}

			h := New(silentLogger, mockSvc)
			router := gin.New()
			
			router.GET("/bookings/my", mockAuthMiddleware(testUserID), h.ListMyBookings())

			req, _ := http.NewRequest(http.MethodGet, "/bookings/my", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedCode, w.Code)
		})
	}
}