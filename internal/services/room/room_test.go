package serviceroom

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/models"
)

type MockRoomSaver struct {
	CreateRoomFunc func(ctx context.Context, id uuid.UUID, name string, description *string, capacity *int) (models.Room, error)
}

func (m *MockRoomSaver) CreateRoom(ctx context.Context, id uuid.UUID, name string, description *string, capacity *int) (models.Room, error) {
	return m.CreateRoomFunc(ctx, id, name, description, capacity)
}

type MockRoomProvider struct {
	ListRoomsFunc func(ctx context.Context) ([]models.Room, error)
}

func (m *MockRoomProvider) ListRooms(ctx context.Context) ([]models.Room, error) {
	return m.ListRoomsFunc(ctx)
}

func TestRoomService_CreateRoom(t *testing.T) {
	silentLogger := slog.New(slog.NewTextHandler(io.Discard, nil))

	desc := "Большая переговорка с проектором"
	capacity := 12

	tests := []struct {
		name        string
		roomName    string
		description *string
		capacity    *int
		mockSaver   func() (models.Room, error)
		wantErr     bool
	}{
		{
			name:        "Успешное создание комнаты",
			roomName:    "Jupiter",
			description: &desc,
			capacity:    &capacity,
			mockSaver: func() (models.Room, error) {
				return models.Room{
					Name:        "Jupiter",
					Description: &desc,
					Capacity:    &capacity,
				}, nil
			},
			wantErr: false,
		},
		{
			name:        "Ошибка базы данных при сохранении",
			roomName:    "Mars",
			description: nil,
			capacity:    nil,
			mockSaver: func() (models.Room, error) {
				return models.Room{}, errors.New("db connection failed")
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			saverMock := &MockRoomSaver{
				CreateRoomFunc: func(ctx context.Context, id uuid.UUID, name string, description *string, capacity *int) (models.Room, error) {
					return tt.mockSaver()
				},
			}

			providerMock := &MockRoomProvider{}

			srv := New(silentLogger, saverMock, providerMock)

			room, err := srv.CreateRoom(context.Background(), tt.roomName, tt.description, tt.capacity)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.roomName, room.Name)
			}
		})
	}
}

func TestRoomService_ListRooms(t *testing.T) {
	silentLogger := slog.New(slog.NewTextHandler(io.Discard, nil))

	tests := []struct {
		name         string
		mockProvider func() ([]models.Room, error)
		wantErr      bool
		wantCount    int
	}{
		{
			name: "Успешное получение списка комнат",
			mockProvider: func() ([]models.Room, error) {
				return []models.Room{
					{Name: "Room 1"},
					{Name: "Room 2"},
				}, nil
			},
			wantErr:   false,
			wantCount: 2,
		},
		{
			name: "Ошибка при получении списка",
			mockProvider: func() ([]models.Room, error) {
				return nil, errors.New("timeout")
			},
			wantErr:   true,
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			saverMock := &MockRoomSaver{}
			
			providerMock := &MockRoomProvider{
				ListRoomsFunc: func(ctx context.Context) ([]models.Room, error) {
					return tt.mockProvider()
				},
			}

			srv := New(silentLogger, saverMock, providerMock)

			rooms, err := srv.ListRooms(context.Background())

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Len(t, rooms, tt.wantCount)
			}
		})
	}
}