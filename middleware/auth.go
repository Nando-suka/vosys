package middleware

import (
	"net/http"
	"strings"
	errpkg "voting-system/errorspkg"
	"voting-system/token"

	"github.com/gin-gonic/gin"
)

type AuthMiddleware struct {
	issuer    *token.Issuer
	AdminRole string
	VoterRole string
}

func NewAuthMiddleware(issuer *token.Issuer) *AuthMiddleware {
	return &AuthMiddleware{
		issuer:    issuer,
		AdminRole: token.RoleAdmin,
		VoterRole: token.RoleVoter,
	}
}

func (a *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			RespondError(c, errpkg.ErrUnauthorizedError())
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			RespondErrorCode(c, http.StatusUnauthorized, "UNAUTHORIZED", "invalid authorization header format")
			c.Abort()
			return
		}

		claims, err := a.issuer.ParseAccessToken(parts[1])
		if err != nil {
			RespondErrorCode(c, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired token")
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("email", claims.Email)
		c.Set("role", claims.Role)
		c.Next()
	}
}

func (a *AuthMiddleware) RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists {
			RespondError(c, errpkg.ErrForbiddenError("role not found in token"))
			c.Abort()
			return
		}

		userRole := role.(string)
		for _, r := range roles {
			if userRole == r {
				c.Next()
				return
			}
		}

		RespondError(c, errpkg.ErrForbiddenError("insufficient permissions"))
		c.Abort()
	}
}
