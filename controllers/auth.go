package controllers

import (
	"net/http"
	errpkg "voting-system/errorspkg"
	"voting-system/middleware"
	"voting-system/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	service *service.AuthService
}

func NewAuthHandler(service *service.AuthService) *AuthHandler {
	return &AuthHandler{
		service: service,
	}
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type RegisterAdminRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=8"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request payload"})
		return
	}

	tokens, err := h.service.Login(req.Email, req.Password, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		middleware.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token":             tokens.AccessToken,
		"access_token_expires_in":  tokens.AccessTokenExpiresIn,
		"refresh_token":            tokens.RefreshToken,
		"refresh_token_expires_in": tokens.RefreshTokenExpiresIn,
		"token_type":               "Bearer",
		"role":                     tokens.Role,
	})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request payload"})
		return
	}

	tokens, err := h.service.Refresh(req.RefreshToken, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		middleware.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token":             tokens.AccessToken,
		"access_token_expires_in":  tokens.AccessTokenExpiresIn,
		"refresh_token":            tokens.RefreshToken,
		"refresh_token_expires_in": tokens.RefreshTokenExpiresIn,
		"token_type":               "Bearer",
		"role":                     tokens.Role,
	})
}

func (h *AuthHandler) RegisterAdmin(c *gin.Context) {
	var req RegisterAdminRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request payload"})
		return
	}

	admin, err := h.service.RegisterAdmin(req.Name, req.Email, req.Password)
	if err != nil {
		middleware.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "admin registered",
		"admin":   admin,
	})
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request payload"})
		return
	}

	userID, ok := c.Get("user_id")
	if !ok {
		middleware.RespondError(c, errpkg.ErrUnauthorizedError())
		return
	}

	if err := h.service.ChangePassword(userID.(uint), req.CurrentPassword, req.NewPassword); err != nil {
		middleware.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "password updated successfully"})
}
