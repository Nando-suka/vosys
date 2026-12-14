package repository

import (
	"context"
	"errors"

	errpkg "voting-system/errorspkg"
	"voting-system/models"
	"voting-system/service"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type VoteRepository struct {
	db *gorm.DB
}

func NewVoteRepository(db *gorm.DB) *VoteRepository {
	return &VoteRepository{db: db}
}

// InTx runs fn inside a database transaction and supplies the transaction
// adapter. The adapter implements service.VoteTx, keeping the ballot invariant
// in the service while the SQL details stay here.
func (r *VoteRepository) InTx(ctx context.Context, fn func(service.VoteTx) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(&voteTx{tx: tx})
	})
}

type voteTx struct {
	tx *gorm.DB
}

// GetVoter reads the voter row with a write lock so concurrent votes for the
// same voter serialise; the second transaction observes voted = true.
func (t *voteTx) GetVoter(ctx context.Context, id uint) (*models.Voter, error) {
	var voter models.Voter
	err := t.tx.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&voter, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errpkg.ErrVoterNotFound(id)
		}
		return nil, err
	}
	return &voter, nil
}

func (t *voteTx) GetCandidate(ctx context.Context, id uint) (*models.Candidate, error) {
	var candidate models.Candidate
	err := t.tx.WithContext(ctx).First(&candidate, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errpkg.ErrCandidateNotFound(id)
		}
		return nil, err
	}
	return &candidate, nil
}

// MarkVoted flips the voter from unvoted to voted. The WHERE clause makes the
// transition conditional, so a duplicate vote cannot win a race even if the
// row lock is unavailable.
func (t *voteTx) MarkVoted(ctx context.Context, voterID, candidateID uint) error {
	res := t.tx.WithContext(ctx).
		Model(&models.Voter{}).
		Where("id = ? AND voted = ?", voterID, false).
		Updates(map[string]any{"voted": true, "candidate_id": candidateID})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errpkg.ErrAlreadyVoted
	}
	return nil
}

func (t *voteTx) IncrementVotes(ctx context.Context, candidateID uint) error {
	res := t.tx.WithContext(ctx).
		Model(&models.Candidate{}).
		Where("id = ?", candidateID).
		UpdateColumn("votes", gorm.Expr("votes + ?", 1))
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errpkg.ErrCandidateNotFound(candidateID)
	}
	return nil
}
