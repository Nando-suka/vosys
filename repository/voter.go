package repository

import (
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

func (r *VoterRepository) Create(voter *models.Voter) error {
	return r.db.Create(voter).Error
}
