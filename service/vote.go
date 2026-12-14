package service

import (
	"context"
	"errors"

	errpkg "voting-system/errorspkg"
)

type VoteService struct {
	repo VoteStore
}

func NewVoteService(repo VoteStore) *VoteService {
	return &VoteService{repo: repo}
}

// Cast applies the ballot invariant in one transaction: the voter must exist,
// must not have voted yet, the candidate must exist, and the candidate's
// counter is incremented exactly once. The store supplies the transaction and
// the atomic primitives; the invariant lives here so it is testable without a
// database.
func (s *VoteService) Cast(ctx context.Context, voterID, candidateID uint) error {
	err := s.repo.InTx(ctx, func(tx VoteTx) error {
		voter, err := tx.GetVoter(ctx, voterID)
		if err != nil {
			return err
		}
		if voter.Voted {
			return errpkg.ErrAlreadyVoted
		}
		if _, err := tx.GetCandidate(ctx, candidateID); err != nil {
			return err
		}
		if err := tx.MarkVoted(ctx, voterID, candidateID); err != nil {
			return err
		}
		return tx.IncrementVotes(ctx, candidateID)
	})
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
