package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/api/response"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/jwt"
)

const (
    ContextUserID = "user_id"
    ContextRole   = "user_role"
)

type TokenVerifier interface {
    Verify(tokenStr string) (jwt.TokenInfo, error)
}

func CheckToken(verifier TokenVerifier) gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            response.Error(c, http.StatusUnauthorized, response.CodeUnauthorized, "authorization header is missing")
            c.Abort()
            return
        }

        parts := strings.Split(authHeader, " ")
        if len(parts) != 2 || parts[0] != "Bearer" {
            response.Error(c, http.StatusUnauthorized, response.CodeUnauthorized, "invalid authorization header format")
            c.Abort()
            return
        }

        tokenStr := parts[1]
        tokenInfo, err := verifier.Verify(tokenStr)
        if err != nil {
            response.Error(c, http.StatusUnauthorized, response.CodeUnauthorized, "invalid or expired token")
            c.Abort()
            return
        }

        c.Set(ContextUserID, tokenInfo.UserID)
        c.Set(ContextRole, tokenInfo.Role)

        c.Next()
    }
}

func RequireRole(allowedRoles ...string) gin.HandlerFunc {
    return func(c *gin.Context) {
        userRole, exists := c.Get(ContextRole)
        if !exists {
            response.Error(c, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
            c.Abort()
            return
        }

        roleStr, ok := userRole.(string)
        if !ok {
            response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "invalid role type in context")
            c.Abort()
            return
        }

        isAllowed := false
        for _, allowed := range allowedRoles {
            if roleStr == allowed {
                isAllowed = true
                break
            }
        }

        if !isAllowed {
            response.Error(c, http.StatusForbidden, response.CodeForbidden, "access denied")
            c.Abort()
            return
        }

        c.Next()
    }
}

func GetUserID(c *gin.Context) (uuid.UUID, error) {
    idValue, exists := c.Get(ContextUserID)
    if !exists {
        return uuid.Nil, http.ErrNoCookie 
    }

    id, ok := idValue.(uuid.UUID)
    if !ok {
        return uuid.Nil, http.ErrNoCookie
    }

    return id, nil
}