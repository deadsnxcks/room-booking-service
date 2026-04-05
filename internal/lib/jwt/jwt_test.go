package jwt

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJWTService(t *testing.T) {
	secret := []byte("super-secret-test-key")
	duration := time.Hour
	userID := uuid.New()
	role := "admin"

	srv := New(secret, duration)

	validToken, err := srv.Generate(userID, role)
	require.NoError(t, err, "Generate() не должен возвращать ошибку")
	require.NotEmpty(t, validToken, "Токен не должен быть пустым")
	
	expiredSrv := New(secret, -time.Hour)
	expiredToken, _ := expiredSrv.Generate(userID, role)

	hackerSrv := New([]byte("hacker-wrong-secret"), duration)
	hackerToken, _ := hackerSrv.Generate(userID, role)

	noneAlgToken, _ := jwt.NewWithClaims(jwt.SigningMethodNone, &userClaims{
		UserID: userID,
		Role:   role,
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)

	tests := []struct {
		name      string
		tokenStr  string
		wantValid bool
		wantErr   bool
		wantRole  string
		wantUID   uuid.UUID
	}{
		{
			name:      "Успешная валидация нормального токена",
			tokenStr:  validToken,
			wantValid: true,
			wantErr:   false,
			wantRole:  role,
			wantUID:   userID,
		},
		{
			name:      "Ошибка: протухший токен (Expired)",
			tokenStr:  expiredToken,
			wantValid: false,
			wantErr:   true,
		},
		{
			name:      "Ошибка: неверная подпись (попытка взлома)",
			tokenStr:  hackerToken,
			wantValid: false,
			wantErr:   true,
		},
		{
			name:      "Ошибка: белиберда вместо токена",
			tokenStr:  "not.a.real.jwt.token",
			wantValid: false,
			wantErr:   true,
		},
		{
			name:      "Ошибка: подмена алгоритма (Уязвимость 'none')",
			tokenStr:  noneAlgToken,
			wantValid: false,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := srv.Verify(tt.tokenStr)

			if tt.wantErr {
				assert.Error(t, err, "Ожидалась ошибка, но её нет")
				assert.False(t, info.Valid, "Токен должен быть помечен как невалидный")
			} else {
				assert.NoError(t, err, "Ошибка не ожидалась")
				assert.True(t, info.Valid, "Токен должен быть валидным")
				assert.Equal(t, tt.wantRole, info.Role, "Роли не совпадают")
				assert.Equal(t, tt.wantUID, info.UserID, "UUID пользователей не совпадают")
			}
		})
	}
}