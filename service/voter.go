package service

import (
	"strings"
	"unicode/utf8"

	errpkg "voting-system/errorspkg"
	"voting-system/models"
	"voting-system/repository"
)

type VoterService struct {
	repo *repository.VoterRepository
}

func NewVoterService(repo *repository.VoterRepository) *VoterService {
	return &VoterService{repo: repo}
}

func (s *VoterService) List() ([]models.Voter, error) {
	return s.repo.FindAll()
}

func (s *VoterService) Create(name, email string) (*models.Voter, error) {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))

	if utf8.RuneCountInString(name) < 2 || utf8.RuneCountInString(name) > 100 {
		return nil, errpkg.ErrInvalidInputError("name must be between 2 and 100 characters")
	}
	if email == "" {
		return nil, errpkg.ErrInvalidInputError("email is required")
	}

	voter := &models.Voter{Name: name, Email: email}
	if err := s.repo.Create(voter); err != nil {
		return nil, errpkg.ErrInvalidInputError("email may already be in use")
	}
	return voter, nil
}
