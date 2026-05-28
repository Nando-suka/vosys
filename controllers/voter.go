package controllers

import (
	"net/http"

	"voting-system/middleware"

	"github.com/gin-gonic/gin"
)

type VoteRequest struct {
	VoterID     uint `json:"voter_id" binding:"required"`
	CandidateID uint `json:"candidate_id" binding:"required"`
}

type CreateVoterRequest struct {
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required,email"`
}

func (h *Handler) GetVoters(c *gin.Context) {
	voters, err := h.Voters.List()
	if err != nil {
		middleware.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, voters)
}

func (h *Handler) CreateVoter(c *gin.Context) {
	var req CreateVoterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request payload"})
		return
	}

	voter, err := h.Voters.Create(req.Name, req.Email)
	if err != nil {
		middleware.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "voter created", "voter": voter})
}

func (h *Handler) Vote(c *gin.Context) {
	var req VoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request payload"})
		return
	}

	if err := h.Votes.Cast(req.VoterID, req.CandidateID); err != nil {
		middleware.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "vote recorded successfully"})
}
