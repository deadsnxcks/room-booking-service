package serviceschedule

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/models"
	"github.com/stretchr/testify/assert"
)

func TestGenerateSlots(t *testing.T) {
	roomID := uuid.New()
	
	baseDate := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		schedule  models.Schedule
		fromDate  time.Time
		daysCount int
		wantCount int
	}{
		{
			name: "Успешная генерация на 1 рабочий день",
			schedule: models.Schedule{
				DaysOfWeek: []int{1, 3, 5},
				StartTime:  "10:00",
				EndTime:    "18:00",
			},
			fromDate:  baseDate,
			daysCount: 1,
			wantCount: 16,
		},
		{
			name: "Попытка сгенерировать в выходной комнаты (пропуск)",
			schedule: models.Schedule{
				DaysOfWeek: []int{1, 3, 5},
			},
			fromDate:  baseDate.AddDate(0, 0, 1),
			daysCount: 1,
			wantCount: 0,
		},
		{
			name: "Генерация на неделю вперед (захват 3 рабочих дней)",
			schedule: models.Schedule{
				DaysOfWeek: []int{1, 3, 5},
				StartTime:  "10:00",
				EndTime:    "12:00",
			},
			fromDate:  baseDate, 
			daysCount: 7,       
			wantCount: 12,      
		},
		{
			name: "Грязное время из БД (микросекунды обрезаются)",
			schedule: models.Schedule{
				DaysOfWeek: []int{1},
				StartTime:  "10:00:00.000000",
				EndTime:    "11:00:00.000000",
			},
			fromDate:  baseDate,
			daysCount: 1,
			wantCount: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateSlots(roomID, tt.schedule, tt.fromDate, tt.daysCount)

			assert.Equal(t, tt.wantCount, len(got), "Количество слотов не совпало")
		})
	}
}