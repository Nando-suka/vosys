package service

import (
	"errors"

	errpkg "voting-system/errorspkg"
	"voting-system/repository"
)

type VoteService struct {
	repo *repository.VoteRepository
}

func NewVoteService(repo *repository.VoteRepository) *VoteService {
	return &VoteService{repo: repo}
}

func (s *VoteService) Cast(voterID, candidateID uint) error {
	err := s.repo.CastVote(voterID, candidateID)
	if err == nil {
		return nil
	}

	if errpkg.Is(err, errpkg.ErrAlreadyVoted) {
		return errpkg.ErrAlreadyVotedError()
	}

	var appErr *errpkg.AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	return err
}
