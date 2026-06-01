package controllers

import (
	"net/http"
	"strings"

	errpkg "voting-system/errorspkg"
	"voting-system/middleware"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	auth         *middleware.AuthMiddleware
	adminEmail   string
	adminPassword string
}

func NewAuthHandler(auth *middleware.AuthMiddleware, adminEmail, adminPassword string) *AuthHandler {
	return &AuthHandler{
		auth:          auth,
		adminEmail:    strings.ToLower(strings.TrimSpace(adminEmail)),
		adminPassword: adminPassword,
	}
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request payload"})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email != h.adminEmail || req.Password != h.adminPassword {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}

	token, err := h.auth.GenerateToken(1, email, h.auth.AdminRole)
	if err != nil {
		middleware.RespondError(c, errpkg.NewAppError("TOKEN_ERROR", "failed to generate token", err))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":      token,
		"token_type": "Bearer",
		"role":       h.auth.AdminRole,
		"expires_in": int(h.auth.TokenExpiry.Seconds()),
	})
}
