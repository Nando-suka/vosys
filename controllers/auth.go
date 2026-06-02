package controllers

import (
	"net/http"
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
