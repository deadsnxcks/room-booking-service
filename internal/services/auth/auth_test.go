package serviceauth

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"

	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/models"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/repository"
)

var errDB = errors.New("database error")

type MockUserRepo struct {
	SaveUserFunc       func(ctx context.Context, id uuid.UUID, email, hash, role string) (models.User, error)
	GetUserByEmailFunc func(ctx context.Context, email string) (models.User, error)
}

func (m *MockUserRepo) SaveUser(ctx context.Context, id uuid.UUID, email, hash, role string) (models.User, error) {
	return m.SaveUserFunc(ctx, id, email, hash, role)
}
func (m *MockUserRepo) GetUserByEmail(ctx context.Context, email string) (models.User, error) {
	return m.GetUserByEmailFunc(ctx, email)
}

type MockJWTGen struct {
	GenerateFunc func(userID uuid.UUID, role string) (string, error)
}

func (m *MockJWTGen) Generate(userID uuid.UUID, role string) (string, error) {
	return m.GenerateFunc(userID, role)
}

func TestAuthService_DummyLogin(t *testing.T) {
	silentLogger := slog.New(slog.NewTextHandler(io.Discard, nil))

	tests := []struct {
		name    string
		role    string
		mockJWT func(uid uuid.UUID, r string) (string, error)
		wantErr error
	}{
		{
			name: "Успех: Admin",
			role: "admin",
			mockJWT: func(uid uuid.UUID, r string) (string, error) {
				return "admin-token", nil
			},
			wantErr: nil,
		},
		{
			name: "Успех: User",
			role: "user",
			mockJWT: func(uid uuid.UUID, r string) (string, error) {
				return "user-token", nil
			},
			wantErr: nil,
		},
		{
			name: "Ошибка: Невалидная роль",
			role: "hacker",
			mockJWT: nil,
			wantErr: domain.ErrInvalidRole,
		},
		{
			name: "Ошибка: Генератор сломался (Admin)",
			role: "admin",
			mockJWT: func(uid uuid.UUID, r string) (string, error) {
				return "", errors.New("jwt error")
			},
			wantErr: errors.New("jwt error"),
		},
		{
			name: "Ошибка: Генератор сломался (User)",
			role: "user",
			mockJWT: func(uid uuid.UUID, r string) (string, error) {
				return "", errors.New("jwt error")
			},
			wantErr: errors.New("jwt error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jwtGen := &MockJWTGen{}
			if tt.mockJWT != nil {
				jwtGen.GenerateFunc = tt.mockJWT
			}

			srv := New(silentLogger, nil, nil, jwtGen)
			token, err := srv.DummyLogin(tt.role)

			if tt.wantErr != nil {
				assert.Error(t, err)
				if errors.Is(tt.wantErr, domain.ErrInvalidRole) {
					assert.ErrorIs(t, err, tt.wantErr)
				} else {
					assert.Contains(t, err.Error(), tt.wantErr.Error())
				}
				assert.Empty(t, token)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, token)
			}
		})
	}
}

func TestAuthService_Register(t *testing.T) {
	silentLogger := slog.New(slog.NewTextHandler(io.Discard, nil))
	email := "test@example.com"
	password := "pass123"
	role := "user"

	tests := []struct {
		name     string
		password string
		mockSave func() (models.User, error)
		wantErr  error
	}{
		{
			name:     "Успешная регистрация",
			password: password,
			mockSave: func() (models.User, error) {
				return models.User{ID: uuid.New(), Email: email, Role: role}, nil
			},
			wantErr: nil,
		},
		{
			name:     "Ошибка: Пользователь уже существует",
			password: password,
			mockSave: func() (models.User, error) {
				return models.User{}, repository.ErrUserAlreadyExists
			},
			wantErr: domain.ErrUserAlreadyExists,
		},
		{
			name:     "Ошибка: База данных упала",
			password: password,
			mockSave: func() (models.User, error) {
				return models.User{}, errDB
			},
			wantErr: errDB,
		},
		{
			name:     "Ошибка: Слишком длинный пароль для bcrypt (>72 байт)",
			password: strings.Repeat("a", 73),
			mockSave: nil,                  
			wantErr:  bcrypt.ErrPasswordTooLong,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockUserRepo{}
			if tt.mockSave != nil {
				repo.SaveUserFunc = func(ctx context.Context, id uuid.UUID, e, hash, r string) (models.User, error) {
					assert.NotEqual(t, tt.password, hash)
					return tt.mockSave()
				}
			}

			srv := New(silentLogger, repo, nil, nil)
			_, err := srv.Register(context.Background(), email, tt.password, role)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestAuthService_Login(t *testing.T) {
	silentLogger := slog.New(slog.NewTextHandler(io.Discard, nil))
	email := "user@test.com"
	password := "secret"
	
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	userID := uuid.New()

	tests := []struct {
		name      string
		inputPass string
		mockGet   func() (models.User, error)
		mockJWT   func(uid uuid.UUID, r string) (string, error)
		wantErr   error
	}{
		{
			name:      "Успешный вход",
			inputPass: password,
			mockGet: func() (models.User, error) {
				return models.User{ID: userID, Email: email, PassHash: string(hash), Role: "user"}, nil
			},
			mockJWT: func(uid uuid.UUID, r string) (string, error) { 
                return "real-jwt-token", nil 
            },
			wantErr:   nil,
		},
		{
			name:      "Ошибка: Пользователь не найден",
			inputPass: password,
			mockGet: func() (models.User, error) {
				return models.User{}, repository.ErrUserNotFound
			},
			mockJWT: nil,
			wantErr: domain.ErrInvalidCredentials,
		},
		{
			name:      "Ошибка: Упала БД при поиске",
			inputPass: password,
			mockGet: func() (models.User, error) {
				return models.User{}, errDB
			},
			mockJWT: nil,
			wantErr: errDB,
		},
		{
			name:      "Ошибка: Неверный пароль",
			inputPass: "wrong_password",
			mockGet: func() (models.User, error) {
				return models.User{ID: userID, Email: email, PassHash: string(hash), Role: "user"}, nil
			},
			mockJWT: nil,
			wantErr: domain.ErrInvalidCredentials,
		},
		{
			name:      "Ошибка: Генерация токена сломалась",
			inputPass: password,
			mockGet: func() (models.User, error) {
				return models.User{ID: userID, Email: email, PassHash: string(hash), Role: "user"}, nil
			},
			mockJWT: func(uid uuid.UUID, r string) (string, error) { 
                return "", errors.New("jwt broken") 
            },
			wantErr: errors.New("jwt broken"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockUserRepo{}
			if tt.mockGet != nil {
				repo.GetUserByEmailFunc = func(ctx context.Context, e string) (models.User, error) {
					return tt.mockGet()
				}
			}
			jwtGen := &MockJWTGen{}
			if tt.mockJWT != nil {
				jwtGen.GenerateFunc = tt.mockJWT
			}

			srv := New(silentLogger, nil, repo, jwtGen)
			token, err := srv.Login(context.Background(), email, tt.inputPass)

			if tt.wantErr != nil {
				assert.Error(t, err)
				if errors.Is(tt.wantErr, domain.ErrInvalidCredentials) {
					assert.ErrorIs(t, err, tt.wantErr)
				} else {
					assert.Contains(t, err.Error(), tt.wantErr.Error())
				}
				assert.Empty(t, token)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, "real-jwt-token", token)
			}
		})
	}
}