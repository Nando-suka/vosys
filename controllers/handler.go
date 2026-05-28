package controllers

import (
	"voting-system/service"
)

type Handler struct {
	Candidates *service.CandidateService
	Voters     *service.VoterService
	Votes      *service.VoteService
}

func NewHandler(
	candidates *service.CandidateService,
	voters *service.VoterService,
	votes *service.VoteService,
) *Handler {
	return &Handler{
		Candidates: candidates,
		Voters:     voters,
		Votes:      votes,
	}
}
