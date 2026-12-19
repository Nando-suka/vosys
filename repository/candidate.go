package repository

import (
	"errors"

	errpkg "voting-system/errorspkg"
	"voting-system/models"

	"gorm.io/gorm"
)

type CandidateRepository struct {
	db *gorm.DB
}

func NewCandidateRepository(db *gorm.DB) *CandidateRepository {
	return &CandidateRepository{db: db}
}

func (r *CandidateRepository) FindAll() ([]models.Candidate, error) {
	var candidates []models.Candidate
	err := r.db.Find(&candidates).Error
	return candidates, err
}

// FindByID returns a domain not-found error so callers never see gorm.ErrRecordNotFound.
func (r *CandidateRepository) FindByID(id uint) (*models.Candidate, error) {
	var candidate models.Candidate
	err := r.db.First(&candidate, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errpkg.ErrCandidateNotFound(id)
		}
		return nil, err
	}
	return &candidate, nil
}

func (r *CandidateRepository) FindRanking() ([]models.Candidate, error) {
	var candidates []models.Candidate
	err := r.db.Order("votes desc").Find(&candidates).Error
	return candidates, err
}

func (r *CandidateRepository) Create(candidate *models.Candidate) error {
	return r.db.Create(candidate).Error
}

func (r *CandidateRepository) Delete(candidate *models.Candidate) error {
	return r.db.Delete(candidate).Error
}
