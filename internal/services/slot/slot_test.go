package serviceslot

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
	ListSlotsFunc func(ctx context.Context, roomId uuid.UUID, targetDate string) ([]models.Slot, error)
}

func (m *MockSlotProvider) ListSlots(ctx context.Context, roomId uuid.UUID, targetDate string) ([]models.Slot, error) {
	return m.ListSlotsFunc(ctx, roomId, targetDate)
}

func TestSlotService_ListSlots(t *testing.T) {
	silentLogger := slog.New(slog.NewTextHandler(io.Discard, nil))

	roomID := uuid.New()
	targetDate := "2026-04-06"
	
	mockSlots := []models.Slot{
		{ID: uuid.New(), RoomID: roomID, Start: time.Now()},
		{ID: uuid.New(), RoomID: roomID, Start: time.Now().Add(time.Hour)},
	}

	tests := []struct {
		name         string
		mockProvider func() ([]models.Slot, error)
		wantCount    int
		wantErr      error
	}{
		{
			name: "Успешное получение слотов",
			mockProvider: func() ([]models.Slot, error) {
				return mockSlots, nil
			},
			wantCount: 2,
			wantErr:   nil,
		},
		{
			name: "Ошибка: Комната не найдена (перехват ошибки)",
			mockProvider: func() ([]models.Slot, error) {
				return nil, repository.ErrRoomNotFound 
			},
			wantCount: 0,
			wantErr:   domain.ErrRoomNotFound, 
		},
		{
			name: "Ошибка: Неизвестная ошибка БД",
			mockProvider: func() ([]models.Slot, error) {
				return nil, errors.New("connection timeout")
			},
			wantCount: 0,
			wantErr:   errors.New("connection timeout"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			providerMock := &MockSlotProvider{
				ListSlotsFunc: func(ctx context.Context, id uuid.UUID, date string) ([]models.Slot, error) {
					assert.Equal(t, roomID, id)
					assert.Equal(t, targetDate, date)
					
					return tt.mockProvider()
				},
			}

			srv := New(silentLogger, providerMock)

			slots, err := srv.ListSlots(context.Background(), roomID, targetDate)

			if tt.wantErr != nil {
				if tt.wantErr == domain.ErrRoomNotFound {
					assert.ErrorIs(t, err, tt.wantErr)
				} else {
					assert.ErrorContains(t, err, tt.wantErr.Error())
				}
			} else {
				require.NoError(t, err)
				assert.Len(t, slots, tt.wantCount)
			}
		})
	}
}