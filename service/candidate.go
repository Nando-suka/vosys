package service

import (
	"errors"
	"strings"
	"unicode/utf8"

	errpkg "voting-system/errorspkg"
	"voting-system/models"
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
		if errors.Is(err, errpkg.ErrNotFound) {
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

// Delete refuses to remove a candidate that already holds votes: the votes
// would be lost and the voter rows would point at a missing candidate.
func (s *CandidateService) Delete(id uint) error {
	candidate, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, errpkg.ErrNotFound) {
			return errpkg.ErrCandidateNotFound(id)
		}
		return err
	}
	if candidate.Votes > 0 {
		return errpkg.ErrInvalidInputError("cannot delete a candidate that already has votes")
	}
	return s.repo.Delete(candidate)
}
