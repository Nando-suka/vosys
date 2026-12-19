package service

import (
	"sync"
	"time"
	"voting-system/models"

	errpkg "voting-system/errorspkg"
)

type fakeCandidateStore struct {
	mu         sync.Mutex
	nextID     uint
	candidates map[uint]*models.Candidate
	createErr  error
	deleteErr  error
}

func newFakeCandidateStore() *fakeCandidateStore {
	return &fakeCandidateStore{nextID: 1, candidates: map[uint]*models.Candidate{}}
}

func (s *fakeCandidateStore) FindAll() ([]models.Candidate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]models.Candidate, 0, len(s.candidates))
	for _, c := range s.candidates {
		out = append(out, *c)
	}
	return out, nil
}

func (s *fakeCandidateStore) FindByID(id uint) (*models.Candidate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.candidates[id]
	if !ok {
		return nil, errpkg.ErrCandidateNotFound(id)
	}
	copy := *c
	return &copy, nil
}

func (s *fakeCandidateStore) FindRanking() ([]models.Candidate, error) {
	return s.FindAll()
}

func (s *fakeCandidateStore) Create(candidate *models.Candidate) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.createErr != nil {
		return s.createErr
	}
	candidate.ID = s.nextID
	s.nextID++
	copy := *candidate
	s.candidates[candidate.ID] = &copy
	return nil
}

func (s *fakeCandidateStore) Delete(candidate *models.Candidate) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.deleteErr != nil {
		return s.deleteErr
	}
	delete(s.candidates, candidate.ID)
	return nil
}

type fakeVoterStore struct {
	mu        sync.Mutex
	nextID    uint
	voters    map[string]*models.Voter
	createErr error
}

func newFakeVoterStore() *fakeVoterStore {
	return &fakeVoterStore{nextID: 1, voters: map[string]*models.Voter{}}
}

func (s *fakeVoterStore) FindAll() ([]models.Voter, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]models.Voter, 0, len(s.voters))
	for _, v := range s.voters {
		out = append(out, *v)
	}
	return out, nil
}

func (s *fakeVoterStore) Create(voter *models.Voter) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.createErr != nil {
		return s.createErr
	}
	if _, exists := s.voters[voter.Email]; exists {
		return errpkg.ErrAlreadyExistsError("email is already registered")
	}
	voter.ID = s.nextID
	s.nextID++
	copy := *voter
	s.voters[voter.Email] = &copy
	return nil
}

type fakeAuthStore struct {
	mu             sync.Mutex
	nextID         uint
	adminsByEmail  map[string]*models.Admin
	adminsByID     map[uint]*models.Admin
	refreshByHash  map[string]*models.RefreshToken
	createAdminErr error
}

func newFakeAuthStore() *fakeAuthStore {
	return &fakeAuthStore{
		nextID:        1,
		adminsByEmail: map[string]*models.Admin{},
		adminsByID:    map[uint]*models.Admin{},
		refreshByHash: map[string]*models.RefreshToken{},
	}
}

func (s *fakeAuthStore) FindAdminByEmail(email string) (*models.Admin, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	admin, ok := s.adminsByEmail[email]
	if !ok {
		return nil, errpkg.ErrAdminNotFound(email)
	}
	copy := *admin
	return &copy, nil
}

func (s *fakeAuthStore) FindAdminByID(id uint) (*models.Admin, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	admin, ok := s.adminsByID[id]
	if !ok {
		return nil, errpkg.ErrAdminNotFound(id)
	}
	copy := *admin
	return &copy, nil
}

func (s *fakeAuthStore) CreateAdmin(admin *models.Admin) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.createAdminErr != nil {
		return s.createAdminErr
	}
	if _, exists := s.adminsByEmail[admin.Email]; exists {
		return errpkg.ErrAlreadyExistsError("admin email already registered")
	}
	admin.ID = s.nextID
	s.nextID++
	copy := *admin
	s.adminsByEmail[admin.Email] = &copy
	s.adminsByID[admin.ID] = &copy
	return nil
}

func (s *fakeAuthStore) UpdateAdminPassword(adminID uint, passwordHash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	admin, ok := s.adminsByID[adminID]
	if !ok {
		return errpkg.ErrAdminNotFound(adminID)
	}
	admin.PasswordHash = passwordHash
	s.adminsByEmail[admin.Email] = admin
	return nil
}

func (s *fakeAuthStore) UpsertRefreshToken(token *models.RefreshToken) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	copy := *token
	s.refreshByHash[token.TokenHash] = &copy
	return nil
}

func (s *fakeAuthStore) FindRefreshTokenByHash(hash string) (*models.RefreshToken, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tok, ok := s.refreshByHash[hash]
	if !ok {
		return nil, errpkg.ErrRefreshTokenNotFound("hash")
	}
	copy := *tok
	if admin, ok := s.adminsByID[tok.AdminID]; ok {
		copy.Admin = *admin
	}
	return &copy, nil
}

func (s *fakeAuthStore) RevokeRefreshToken(id string, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, tok := range s.refreshByHash {
		if tok.ID == id && tok.RevokedAt == nil {
			tok.RevokedAt = &now
			return nil
		}
	}
	return errpkg.ErrRefreshTokenNotFound(id)
}

type fakeIssuer struct {
	ttl time.Duration
}

func (f fakeIssuer) GenerateAccessToken(userID uint, email, role string) (string, error) {
	return "access-token", nil
}

func (f fakeIssuer) AccessTokenTTL() time.Duration {
	if f.ttl == 0 {
		return 15 * time.Minute
	}
	return f.ttl
}
