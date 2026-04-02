package jwt

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type TokenInfo struct {
	UserID uuid.UUID
	Role   string
	Valid  bool
}

type userClaims struct {
	jwt.RegisteredClaims
	UserID uuid.UUID 		`json:"user_id"`
	Role   string			`json:"role"`
}

type JWTService struct {
	secret   []byte
	duration time.Duration
}

func New(
	secret []byte, 
	duration time.Duration,
) *JWTService {
	return &JWTService{
		secret: secret,
		duration: duration,
	}
}

func (s *JWTService) Generate(
	userID uuid.UUID, 
	role string,
) (string, error) {
    claims := userClaims{
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.duration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
        },
        UserID: userID,
		Role: role,
    }

    token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, &claims).SignedString(s.secret)
    if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return token, nil
}

func (s *JWTService) Verify(
	tokenStr string,
) (TokenInfo, error) {
    t, err := jwt.ParseWithClaims(
        tokenStr,
        &userClaims{},
        func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return s.secret, nil
		},
    )

    if err != nil {
		return TokenInfo{Valid: false}, fmt.Errorf("token verification failed: %w", err)
	}

	claims, ok := t.Claims.(*userClaims)
	if !ok || !t.Valid {
		return TokenInfo{Valid: false}, fmt.Errorf("invalid token claims")
	}

	return TokenInfo{
		UserID: claims.UserID,
		Role:   claims.Role,
		Valid:  true,
	}, nil
}