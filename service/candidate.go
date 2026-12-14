package service

import (
	"strings"
	"unicode/utf8"

	errpkg "voting-system/errorspkg"
	"voting-system/models"

	"gorm.io/gorm"
)

type CandidateService struct {
	repo CandidateStore
}

func NewCandidateService(repo CandidateStore) *CandidateService {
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
	name = strings.TrimSpace(name)
	country = strings.TrimSpace(country)

	if utf8.RuneCountInString(name) < 2 || utf8.RuneCountInString(name) > 100 {
		return nil, errpkg.ErrInvalidInputError("name must be between 2 and 100 characters")
	}
	if country == "" {
		return nil, errpkg.ErrInvalidInputError("country is required")
	}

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
