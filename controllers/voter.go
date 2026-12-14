package controllers

import (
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
	middleware.RespondList(c, voters, len(voters), "voters retrieved")
}

func (h *Handler) CreateVoter(c *gin.Context) {
	var req CreateVoterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.RespondErrorCode(c, 400, "INVALID_INPUT", "invalid request payload")
		return
	}

	voter, err := h.Voters.Create(req.Name, req.Email)
	if err != nil {
		middleware.RespondError(c, err)
		return
	}

	middleware.RespondCreated(c, voter, "voter created")
}

func (h *Handler) Vote(c *gin.Context) {
	var req VoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.RespondErrorCode(c, 400, "INVALID_INPUT", "invalid request payload")
		return
	}

	if err := h.Votes.Cast(c.Request.Context(), req.VoterID, req.CandidateID); err != nil {
		middleware.RespondError(c, err)
		return
	}

	middleware.RespondOK(c, nil, "vote recorded successfully")
}
