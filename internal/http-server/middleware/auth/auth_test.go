package auth

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/jwt"
)

type MockVerifier struct {
	VerifyFunc func(tokenStr string) (jwt.TokenInfo, error)
}

func (m *MockVerifier) Verify(tokenStr string) (jwt.TokenInfo, error) {
	return m.VerifyFunc(tokenStr)
}

func TestCheckToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	testID := uuid.New()

	tests := []struct {
		name           string
		authHeader     string
		mockVerify     func(string) (jwt.TokenInfo, error)
		expectedStatus int
	}{
		{
			name:       "Успешная проверка токена",
			authHeader: "Bearer valid-token",
			mockVerify: func(s string) (jwt.TokenInfo, error) {
				return jwt.TokenInfo{UserID: testID, Role: "admin", Valid: true}, nil
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Ошибка: Отсутствует заголовок",
			authHeader:     "",
			mockVerify:     nil,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Ошибка: Неверный формат заголовка",
			authHeader:     "Token 123",
			mockVerify:     nil,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:       "Ошибка: Токен невалиден",
			authHeader: "Bearer bad-token",
			mockVerify: func(s string) (jwt.TokenInfo, error) {
				return jwt.TokenInfo{}, errors.New("invalid token")
			},
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, r := gin.CreateTestContext(w)

			mv := &MockVerifier{}
			if tt.mockVerify != nil {
				mv.VerifyFunc = tt.mockVerify
			}

			r.Use(CheckToken(mv))
			r.GET("/test", func(c *gin.Context) { c.Status(http.StatusOK) })

			c.Request, _ = http.NewRequest(http.MethodGet, "/test", nil)
			if tt.authHeader != "" {
				c.Request.Header.Set("Authorization", tt.authHeader)
			}

			r.ServeHTTP(w, c.Request)
			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestRequireRole(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		contextRole    interface{}
		allowedRoles   []string
		expectedStatus int
	}{
		{
			name:           "Успех: Роль совпадает",
			contextRole:    "admin",
			allowedRoles:   []string{"admin", "editor"},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Ошибка: Роль не разрешена",
			contextRole:    "user",
			allowedRoles:   []string{"admin"},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "Ошибка: Роли нет в контексте",
			contextRole:    nil,
			allowedRoles:   []string{"admin"},
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			_, r := gin.CreateTestContext(w)

			r.Use(func(c *gin.Context) {
				if tt.contextRole != nil {
					c.Set(ContextRole, tt.contextRole)
				}
				c.Next()
			})
			r.Use(RequireRole(tt.allowedRoles...))
			r.GET("/test", func(c *gin.Context) { c.Status(http.StatusOK) })

			req, _ := http.NewRequest(http.MethodGet, "/test", nil)
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestGetUserID(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	id := uuid.New()

	c.Set(ContextUserID, id)
	resID, err := GetUserID(c)
	assert.NoError(t, err)
	assert.Equal(t, id, resID)

	c, _ = gin.CreateTestContext(httptest.NewRecorder())
	resID, err = GetUserID(c)
	assert.Error(t, err)
	assert.Equal(t, uuid.Nil, resID)
}