package controllers

import (
	"strconv"

	"voting-system/middleware"

	"github.com/gin-gonic/gin"
)

type CreateCandidateRequest struct {
	Name    string `json:"name" binding:"required"`
	Country string `json:"country" binding:"required"`
}

func (h *Handler) GetCandidates(c *gin.Context) {
	candidates, err := h.Candidates.List()
	if err != nil {
		middleware.RespondError(c, err)
		return
	}
	middleware.RespondList(c, candidates, len(candidates), "candidates retrieved")
}

func (h *Handler) GetCandidateByID(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		middleware.RespondErrorCode(c, 400, "INVALID_INPUT", "invalid candidate id")
		return
	}

	candidate, err := h.Candidates.GetByID(id)
	if err != nil {
		middleware.RespondError(c, err)
		return
	}
	middleware.RespondOK(c, candidate, "candidate retrieved")
}

func (h *Handler) GetCandidateRanking(c *gin.Context) {
	candidates, err := h.Candidates.Ranking()
	if err != nil {
		middleware.RespondError(c, err)
		return
	}
	middleware.RespondList(c, candidates, len(candidates), "ranking retrieved")
}

func (h *Handler) CreateCandidate(c *gin.Context) {
	var req CreateCandidateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.RespondErrorCode(c, 400, "INVALID_INPUT", "invalid request payload")
		return
	}

	candidate, err := h.Candidates.Create(req.Name, req.Country)
	if err != nil {
		middleware.RespondError(c, err)
		return
	}

	middleware.RespondCreated(c, candidate, "candidate created")
}

func (h *Handler) DeleteCandidate(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		middleware.RespondErrorCode(c, 400, "INVALID_INPUT", "invalid candidate id")
		return
	}

	if err := h.Candidates.Delete(id); err != nil {
		middleware.RespondError(c, err)
		return
	}

	middleware.RespondOK(c, nil, "candidate deleted")
}

func parseID(raw string) (uint, error) {
	id, err := strconv.ParseUint(raw, 10, 32)
	return uint(id), err
}
