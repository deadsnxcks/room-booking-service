package serviceauth

import (
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/logger/sl"
)

var (
    dummyAdminID = uuid.MustParse("00000000-0000-0000-0000-000000000001")
    dummyUserID  = uuid.MustParse("00000000-0000-0000-0000-000000000002")
)

type AuthService struct {
	log *slog.Logger
	jwtService JWTGenerator
}

type JWTGenerator interface {
    Generate(userID uuid.UUID, role string) (string, error)
}

func New(
	log *slog.Logger, 
	jwtService JWTGenerator,
) *AuthService {
	return &AuthService{
		log: log,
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