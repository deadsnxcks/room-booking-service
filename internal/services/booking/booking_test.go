package servicebooking

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/models"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/repository"
)

type MockSlotProvider struct {
	GetSlotByIDFunc func(ctx context.Context, id uuid.UUID) (models.Slot, error)
}
func (m *MockSlotProvider) GetSlotByID(ctx context.Context, id uuid.UUID) (models.Slot, error) {
	return m.GetSlotByIDFunc(ctx, id)
}

type MockBookingSaver struct {
	SaveBookingFunc func(ctx context.Context, id, slotID, userID uuid.UUID, confLink string) (models.Booking, error)
}
func (m *MockBookingSaver) SaveBooking(ctx context.Context, id, slotID, userID uuid.UUID, confLink string) (models.Booking, error) {
	return m.SaveBookingFunc(ctx, id, slotID, userID, confLink)
}

type MockConferenceProvider struct {
	GenerateLinkFunc func(ctx context.Context) (string, error)
}
func (m *MockConferenceProvider) GenerateLink(ctx context.Context) (string, error) {
	return m.GenerateLinkFunc(ctx)
}

type MockBookingProvider struct {
    ListAllBookingsFunc      func(ctx context.Context, limit, offset int) ([]models.Booking, int, error)
    ListBookingsByUserIDFunc func(ctx context.Context, userID uuid.UUID) ([]models.Booking, error)
    GetBookingByIDFunc       func(ctx context.Context, id uuid.UUID) (models.Booking, error)
    UpdateBookingStatusFunc  func(ctx context.Context, id uuid.UUID, status string) error
}

func (m *MockBookingProvider) ListAllBookings(ctx context.Context, limit, offset int) ([]models.Booking, int, error) {
    return m.ListAllBookingsFunc(ctx, limit, offset)
}
func (m *MockBookingProvider) ListBookingsByUserID(ctx context.Context, userID uuid.UUID) ([]models.Booking, error) {
    return m.ListBookingsByUserIDFunc(ctx, userID)
}
func (m *MockBookingProvider) GetBookingByID(ctx context.Context, id uuid.UUID) (models.Booking, error) {
    return m.GetBookingByIDFunc(ctx, id)
}
func (m *MockBookingProvider) UpdateBookingStatus(ctx context.Context, id uuid.UUID, status string) error {
    return m.UpdateBookingStatusFunc(ctx, id, status)
}

func TestBookingService_CreateBooking(t *testing.T) {
	silentLogger := slog.New(slog.NewTextHandler(io.Discard, nil))

	userID := uuid.New()
	slotID := uuid.New()
	futureTime := time.Now().UTC().Add(24 * time.Hour)
	pastTime := time.Now().UTC().Add(-24 * time.Hour)

	tests := []struct {
		name           string
		createConfLink bool
		
		mockSlot func() (models.Slot, error)
		mockConf func() (string, error)
		mockSave func() (models.Booking, error)
		
		wantErr error 
	}{
		{
			name: "Успешное бронирование БЕЗ ссылки",
			createConfLink: false,
			mockSlot: func() (models.Slot, error) {
				return models.Slot{ID: slotID, Start: futureTime}, nil
			},
			mockConf: nil,
			mockSave: func() (models.Booking, error) {
				return models.Booking{SlotID: slotID, UserID: userID}, nil
			},
			wantErr: nil,
		},
		{
			name: "Успешное бронирование СО ссылкой",
			createConfLink: true,
			mockSlot: func() (models.Slot, error) {
				return models.Slot{ID: slotID, Start: futureTime}, nil
			},
			mockConf: func() (string, error) {
				return "https://meet.google.com/abc-defg-hij", nil
			},
			mockSave: func() (models.Booking, error) {
				return models.Booking{SlotID: slotID, UserID: userID, ConferenceLink: "https://..."}, nil
			},
			wantErr: nil,
		},
		{
			name: "Ошибка: Слот в прошлом",
			createConfLink: false,
			mockSlot: func() (models.Slot, error) {
				return models.Slot{ID: slotID, Start: pastTime}, nil
			},
			mockConf: nil,
			mockSave: nil,
			wantErr:  domain.ErrSlotInPast,
		},
		{
			name: "Ошибка: Слот не найден в БД",
			createConfLink: false,
			mockSlot: func() (models.Slot, error) {
				return models.Slot{}, repository.ErrSlotNotFound
			},
			mockConf: nil,
			mockSave: nil,
			wantErr:  domain.ErrSlotNotFound,
		},
		{
			name: "Ошибка: Конференция упала",
			createConfLink: true,
			mockSlot: func() (models.Slot, error) {
				return models.Slot{ID: slotID, Start: futureTime}, nil
			},
			mockConf: func() (string, error) {
				return "", errors.New("timeout zoom api") 
			},
			mockSave: nil,
			wantErr:  domain.ErrConferenceServiceUnavailable,
		},
		{
			name: "Ошибка: Кто-то успел занять слот раньше нас",
			createConfLink: false,
			mockSlot: func() (models.Slot, error) {
				return models.Slot{ID: slotID, Start: futureTime}, nil
			},
			mockConf: nil,
			mockSave: func() (models.Booking, error) {
				return models.Booking{}, repository.ErrSlotAlreadyBooked 
			},
			wantErr:  domain.ErrSlotAlreadyBooked,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			slotMock := &MockSlotProvider{
				GetSlotByIDFunc: func(ctx context.Context, id uuid.UUID) (models.Slot, error) {
					return tt.mockSlot()
				},
			}
			
			confMock := &MockConferenceProvider{}
			if tt.mockConf != nil {
				confMock.GenerateLinkFunc = func(ctx context.Context) (string, error) {
					return tt.mockConf()
				}
			}

			saveMock := &MockBookingSaver{}
			if tt.mockSave != nil {
				saveMock.SaveBookingFunc = func(ctx context.Context, id, slotID, userID uuid.UUID, confLink string) (models.Booking, error) {
					return tt.mockSave()
				}
			}

			dummyProvider := &MockBookingProvider{}

			srv := New(silentLogger, saveMock, dummyProvider, slotMock, confMock)

			_, err := srv.CreateBooking(context.Background(), slotID, userID, tt.createConfLink)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestBookingService_CancelBooking(t *testing.T) {
    silentLogger := slog.New(slog.NewTextHandler(io.Discard, nil))
    
    userID := uuid.New()
    otherUserID := uuid.New()
    bookingID := uuid.New()

    tests := []struct {
        name        string
        currentUID  uuid.UUID
        mockGet     func() (models.Booking, error)
        mockUpdate  func() error
        wantErr     error
        wantStatus  string
    }{
        {
            name: "Успешная отмена",
            currentUID: userID,
            mockGet: func() (models.Booking, error) {
                return models.Booking{ID: bookingID, UserID: userID, Status: "confirmed"}, nil
            },
            mockUpdate: func() error { return nil },
            wantErr:    nil,
            wantStatus: "cancelled",
        },
        {
            name: "Ошибка: Бронь не найдена",
            currentUID: userID,
            mockGet: func() (models.Booking, error) {
                return models.Booking{}, repository.ErrBookingNotFound
            },
            mockUpdate: nil,
            wantErr:    domain.ErrBookingNotFound,
        },
        {
            name: "Ошибка: Попытка отменить чужую бронь",
            currentUID: userID,
            mockGet: func() (models.Booking, error) {
                return models.Booking{ID: bookingID, UserID: otherUserID}, nil
            },
            mockUpdate: nil,
            wantErr:    domain.ErrAnotherUser,
        },
        {
            name: "Уже отменено (просто возврат)",
            currentUID: userID,
            mockGet: func() (models.Booking, error) {
                return models.Booking{ID: bookingID, UserID: userID, Status: "cancelled"}, nil
            },
            mockUpdate: nil,
            wantErr:    nil,
            wantStatus: "cancelled",
        },
        {
            name: "Ошибка БД при обновлении статуса",
            currentUID: userID,
            mockGet: func() (models.Booking, error) {
                return models.Booking{ID: bookingID, UserID: userID, Status: "confirmed"}, nil
            },
            mockUpdate: func() error { return errors.New("db error") },
            wantErr:    errors.New("db error"),
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            providerMock := &MockBookingProvider{
                GetBookingByIDFunc: func(ctx context.Context, id uuid.UUID) (models.Booking, error) {
                    return tt.mockGet()
                },
                UpdateBookingStatusFunc: func(ctx context.Context, id uuid.UUID, status string) error {
                    if tt.mockUpdate != nil {
                        return tt.mockUpdate()
                    }
                    return nil
                },
            }

            srv := New(silentLogger, &MockBookingSaver{}, providerMock, &MockSlotProvider{}, &MockConferenceProvider{})

            res, err := srv.CancelBooking(context.Background(), bookingID, tt.currentUID)

            if tt.wantErr != nil {
                assert.Error(t, err)
                if errors.Is(tt.wantErr, domain.ErrBookingNotFound) || errors.Is(tt.wantErr, domain.ErrAnotherUser) {
                    assert.ErrorIs(t, err, tt.wantErr)
                }
            } else {
                require.NoError(t, err)
                assert.Equal(t, tt.wantStatus, res.Status)
            }
		})
	}
}