package service

import (
	errpkg "voting-system/errorspkg"
	"voting-system/models"
	"voting-system/repository"

	"gorm.io/gorm"
)

type CandidateService struct {
	repo *repository.CandidateRepository
}

func NewCandidateService(repo *repository.CandidateRepository) *CandidateService {
	return &CandidateService{repo: repo}
}

func (s *CandidateService) List() ([]models.Candidate, error) {
	return s.repo.FindAll()
}

func (s *CandidateService) GetByID(id uint) (*models.Candidate, error) {
	candidate, err := s.repo.FindByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errpkg.ErrCandidateNotFound(id)
		}
		return nil, err
	}
	return candidate, nil
}

func (s *CandidateService) Ranking() ([]models.Candidate, error) {
	return s.repo.FindRanking()
}

func (s *CandidateService) Create(name, country string) (*models.Candidate, error) {
	candidate := &models.Candidate{Name: name, Country: country}
	if err := s.repo.Create(candidate); err != nil {
		return nil, err
	}
	return candidate, nil
}

func (s *CandidateService) Delete(id uint) error {
	candidate, err := s.repo.FindByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return errpkg.ErrCandidateNotFound(id)
		}
		return err
	}
	return s.repo.Delete(candidate)
}
