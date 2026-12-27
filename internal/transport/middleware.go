package transport

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"os"

	"github.com/clerk/clerk-sdk-go/v2"
	"github.com/clerk/clerk-sdk-go/v2/user"
	"github.com/copernicus-ml/web-service/internal/repositories"
	"github.com/gin-gonic/gin"
)

type SessionCustomClaims struct {
	Role string `json:"role"`
}

type AuthMiddleware struct {
	userStore         UserStoreRepo
	internalAccessKey string
}

func NewAuthMiddleware(userStore UserStoreRepo) *AuthMiddleware {
	internalAccessKey := os.Getenv("INTERNAL_ACCESS_KEY")
	return &AuthMiddleware{
		userStore:         userStore,
		internalAccessKey: internalAccessKey,
	}
}

func (m *AuthMiddleware) SessionAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, ok := clerk.SessionClaimsFromContext(c.Request.Context())
		if !ok {
			Fail(c, http.StatusUnauthorized, "unauthorized request")
			c.Abort()
			return
		}
		clerkUserID := claims.Subject
		userID, err := m.userStore.ValidateUser(c.Request.Context(), clerkUserID)
		if errors.Is(err, repositories.ErrorSuspended) {
			Fail(c, http.StatusUnauthorized, "user account suspended")
			c.Abort()
			return
		}
		if errors.Is(err, repositories.ErrorRateLimit) {
			Fail(c, http.StatusTooManyRequests, "rate limit exceeded")
			c.Abort()
			return
		}
		if errors.Is(err, repositories.ErrorServer) {
			Fail(c, http.StatusInternalServerError, "failed to query database")
			c.Abort()
			return
		}
		usr, err := user.Get(c.Request.Context(), claims.Subject)
		if err != nil {
			Fail(c, http.StatusInternalServerError, "clerk client failed to get user info")
			c.Abort()
			return
		}
		if usr.Banned {
			Fail(c, http.StatusUnauthorized, "user account suspended")
			c.Abort()
			return
		}
		c.Set(contextUserIDKey, userID)
		c.Next()
	}
}

func (m *AuthMiddleware) InternalServiceMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		providedKey := c.GetHeader("X-Internal-Access-Key")
		expectedKey := m.internalAccessKey
		if expectedKey == "" ||
			subtle.ConstantTimeCompare([]byte(providedKey), []byte(expectedKey)) != 1 {
			Fail(c, http.StatusUnauthorized, "unauthorized request")
			c.Abort()
			return
		}
		c.Next()
	}
}
