package repository

import (
	errpkg "voting-system/errorspkg"
	"voting-system/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type VoteRepository struct {
	db *gorm.DB
}

func NewVoteRepository(db *gorm.DB) *VoteRepository {
	return &VoteRepository{db: db}
}

// CastVote records one vote inside a transaction with row locking.
func (r *VoteRepository) CastVote(voterID, candidateID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var voter models.Voter
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&voter, voterID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return errpkg.ErrVoterNotFound(voterID)
			}
			return err
		}

		if voter.Voted {
			return errpkg.ErrAlreadyVoted
		}

		var candidate models.Candidate
		if err := tx.First(&candidate, candidateID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return errpkg.ErrCandidateNotFound(candidateID)
			}
			return err
		}

		voter.Voted = true
		voter.CandidateID = candidateID
		if err := tx.Save(&voter).Error; err != nil {
			return err
		}

		return tx.Model(&models.Candidate{}).
			Where("id = ?", candidateID).
			UpdateColumn("votes", gorm.Expr("votes + ?", 1)).Error
	})
}
