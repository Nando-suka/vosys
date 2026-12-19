package service

import (
	"strings"
	"unicode/utf8"

	errpkg "voting-system/errorspkg"
	"voting-system/models"
)

type VoterService struct {
	repo VoterStore
}

func NewVoterService(repo VoterStore) *VoterService {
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
		// Duplicate emails arrive as ALREADY_EXISTS from the repository; any
		// other failure must keep its real cause instead of becoming a 400.
		return nil, err
	}
	return voter, nil
}
