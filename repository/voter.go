package repository

import (
	"errors"

	errpkg "voting-system/errorspkg"
	"voting-system/models"

	"gorm.io/gorm"
)

type VoterRepository struct {
	db *gorm.DB
}

func NewVoterRepository(db *gorm.DB) *VoterRepository {
	return &VoterRepository{db: db}
}

func (r *VoterRepository) FindAll() ([]models.Voter, error) {
	var voters []models.Voter
	err := r.db.Preload("Candidate").Find(&voters).Error
	return voters, err
}

// Create reports a duplicate email as a conflict; every other failure stays a
// real error so callers do not turn an outage into a validation message.
func (r *VoterRepository) Create(voter *models.Voter) error {
	err := r.db.Create(voter).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return errpkg.ErrAlreadyExistsError("email is already registered")
		}
		return err
	}
	return nil
}
