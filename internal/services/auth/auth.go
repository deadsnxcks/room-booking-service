package serviceauth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/models"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/logger/sl"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

var (
    dummyAdminID = uuid.MustParse("00000000-0000-0000-0000-000000000001")
    dummyUserID  = uuid.MustParse("00000000-0000-0000-0000-000000000002")
)

type AuthService struct {
	log 			*slog.Logger
	userSaver    	UserSaver
	userProvider 	UserProvider
	jwtService 		JWTGenerator
}

type UserSaver interface {
	SaveUser(ctx context.Context, id uuid.UUID, email string, passHash string, role string) (models.User, error)
}

type UserProvider interface {
	GetUserByEmail(ctx context.Context, email string) (models.User, error)
}

type JWTGenerator interface {
    Generate(userID uuid.UUID, role string) (string, error)
}

func New(
	log *slog.Logger, 
	userSaver UserSaver,
	userProvider UserProvider,
	jwtService JWTGenerator,
) *AuthService {
	return &AuthService{
		log: log,
		userSaver: userSaver,
		userProvider: userProvider,
		jwtService: jwtService,
	}
}

func (s *AuthService) DummyLogin(role string) (string, error) {
	const op = "services.auth.DummyLogin"
	
	log := s.log.With(slog.String("op", op))

	var token string
	var err error

	log.Info("generating dummy token", slog.String("role", role))

	switch role {
	case "admin":
		token, err = s.jwtService.Generate(dummyAdminID, "admin")
		if err != nil {
			log.Error("failed to generate token", sl.Err(err))
			return "", fmt.Errorf("%s: %w", op, err)
		}
	case "user":
		token, err = s.jwtService.Generate(dummyUserID, "user")
		if err != nil {
			log.Error("failed to generate token", sl.Err(err))
			return "", fmt.Errorf("%s: %w", op, err)
		}
	default:
		log.Error("invalid role", slog.String("role", role))
		return "", fmt.Errorf("%s: %w", op, domain.ErrInvalidRole)
	}

	log.Info("successfully generated dummy token", slog.String("role", role))

	return token, nil
}

func (s *AuthService) Register(
	ctx context.Context, 
	email, 
	password,
	role string,
) (models.User, error) {
	const op = "services.auth.Register"
	log := s.log.With(slog.String("op", op), slog.String("email", email))

	log.Info("registering user")

	passHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Error("failed to generate password hash", sl.Err(err))
		return models.User{}, fmt.Errorf("%s: %w", op, err)
	}

	user, err := s.userSaver.SaveUser(ctx, uuid.New(), email, string(passHash), role)
	if err != nil {
		if errors.Is(err, repository.ErrUserAlreadyExists) {
			log.Warn("user already exists")
			return models.User{}, fmt.Errorf("%s: %w", op, domain.ErrUserAlreadyExists)
		}

		log.Error("failed to save user", sl.Err(err))
		return models.User{}, fmt.Errorf("%s: %w", op, err)
	}

	log.Info("user registered successfully")
	return user, nil
}

func (s *AuthService) Login(
	ctx context.Context, 
	email, 
	password string,
) (string, error) {
	const op = "services.auth.Login"
	log := s.log.With(slog.String("op", op), slog.String("email", email))

	log.Info("attempting login")

	user, err := s.userProvider.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			log.Warn("user not found")
			return "", fmt.Errorf("%s: %w", op, domain.ErrInvalidCredentials)
		}
		log.Error("failed to get user", sl.Err(err))
		return "", fmt.Errorf("%s: %w", op, err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PassHash), []byte(password)); err != nil {
		log.Warn("invalid password")
		return "", fmt.Errorf("%s: %w", op, domain.ErrInvalidCredentials)
	}

	token, err := s.jwtService.Generate(user.ID, user.Role)
	if err != nil {
		log.Error("failed to generate token", sl.Err(err))
		return "", fmt.Errorf("%s: %w", op, err)
	}

	log.Info("user logged in successfully", slog.String("role", user.Role))
	return token, nil
}