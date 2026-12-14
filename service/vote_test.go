package service

import (
	"context"
	"errors"
	"sync"
	"testing"

	errpkg "voting-system/errorspkg"
	"voting-system/models"

	"gorm.io/gorm"
)

// appCode returns the AppError code carried by err, or "" when err is not an
// AppError. It keeps assertions readable without exposing errorspkg internals.
func appCode(err error) string {
	var appErr *errpkg.AppError
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	return ""
}

func testVoter(id uint, voted bool) models.Voter {
	return models.Voter{Model: gorm.Model{ID: id}, Voted: voted}
}

func testCandidate(id uint, votes int) models.Candidate {
	return models.Candidate{Model: gorm.Model{ID: id}, Votes: votes}
}

// fakeVoteStore is an in-memory VoteStore. InTx holds a mutex for the whole
// transaction and works on copies, committing them only when fn succeeds.
// That mirrors a serialised, all-or-nothing database transaction closely
// enough to test the ballot invariant without MySQL.
type fakeVoteStore struct {
	mu         sync.Mutex
	voters     map[uint]*models.Voter
	candidates map[uint]*models.Candidate
	// incrementErr, when set, makes IncrementVotes fail after MarkVoted has
	// already mutated the transaction copy. It exists to prove that a failing
	// step rolls the whole ballot back.
	incrementErr error
}

func newFakeVoteStore() *fakeVoteStore {
	return &fakeVoteStore{
		voters:     map[uint]*models.Voter{},
		candidates: map[uint]*models.Candidate{},
	}
}

func (s *fakeVoteStore) addVoter(voter models.Voter) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.voters[voter.ID] = &voter
}

func (s *fakeVoteStore) addCandidate(candidate models.Candidate) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.candidates[candidate.ID] = &candidate
}

func (s *fakeVoteStore) InTx(ctx context.Context, fn func(VoteTx) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tx := &fakeVoteTx{
		voters:       cloneVoters(s.voters),
		candidates:   cloneCandidates(s.candidates),
		incrementErr: s.incrementErr,
	}
	if err := fn(tx); err != nil {
		return err
	}
	s.voters = tx.voters
	s.candidates = tx.candidates
	return nil
}

func (s *fakeVoteStore) voter(id uint) models.Voter {
	s.mu.Lock()
	defer s.mu.Unlock()
	return *s.voters[id]
}

func (s *fakeVoteStore) candidate(id uint) models.Candidate {
	s.mu.Lock()
	defer s.mu.Unlock()
	return *s.candidates[id]
}

type fakeVoteTx struct {
	voters       map[uint]*models.Voter
	candidates   map[uint]*models.Candidate
	incrementErr error
}

func (t *fakeVoteTx) GetVoter(ctx context.Context, id uint) (*models.Voter, error) {
	voter, ok := t.voters[id]
	if !ok {
		return nil, errpkg.ErrVoterNotFound(id)
	}
	copy := *voter
	return &copy, nil
}

func (t *fakeVoteTx) GetCandidate(ctx context.Context, id uint) (*models.Candidate, error) {
	candidate, ok := t.candidates[id]
	if !ok {
		return nil, errpkg.ErrCandidateNotFound(id)
	}
	copy := *candidate
	return &copy, nil
}

func (t *fakeVoteTx) MarkVoted(ctx context.Context, voterID, candidateID uint) error {
	voter, ok := t.voters[voterID]
	if !ok {
		return errpkg.ErrVoterNotFound(voterID)
	}
	if voter.Voted {
		return errpkg.ErrAlreadyVoted
	}
	voter.Voted = true
	voter.CandidateID = candidateID
	return nil
}

func (t *fakeVoteTx) IncrementVotes(ctx context.Context, candidateID uint) error {
	if t.incrementErr != nil {
		return t.incrementErr
	}
	candidate, ok := t.candidates[candidateID]
	if !ok {
		return errpkg.ErrCandidateNotFound(candidateID)
	}
	candidate.Votes++
	return nil
}

func cloneVoters(in map[uint]*models.Voter) map[uint]*models.Voter {
	out := make(map[uint]*models.Voter, len(in))
	for id, voter := range in {
		copy := *voter
		out[id] = &copy
	}
	return out
}

func cloneCandidates(in map[uint]*models.Candidate) map[uint]*models.Candidate {
	out := make(map[uint]*models.Candidate, len(in))
	for id, candidate := range in {
		copy := *candidate
		out[id] = &copy
	}
	return out
}

func TestVoteServiceCast(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		voter        models.Voter
		candidate    models.Candidate
		hasCandidate bool
		wantErr      error
		wantCode     string
	}{
		{
			name:         "success",
			voter:        testVoter(1, false),
			candidate:    testCandidate(2, 0),
			hasCandidate: true,
		},
		{
			name:         "already voted",
			voter:        testVoter(1, true),
			candidate:    testCandidate(2, 3),
			hasCandidate: true,
			wantErr:      errpkg.ErrAlreadyVoted,
			wantCode:     "ALREADY_VOTED",
		},
		{
			name:     "candidate missing",
			voter:    testVoter(1, false),
			wantErr:  errpkg.ErrNotFound,
			wantCode: "CANDIDATE_NOT_FOUND",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			store := newFakeVoteStore()
			store.addVoter(tt.voter)
			if tt.hasCandidate {
				store.addCandidate(tt.candidate)
			}

			err := NewVoteService(store).Cast(context.Background(), tt.voter.ID, 2)

			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if !errpkg.Is(err, tt.wantErr) {
				t.Fatalf("expected %v, got %v", tt.wantErr, err)
			}
			if tt.wantCode != "" && appCode(err) != tt.wantCode {
				t.Fatalf("expected code %q, got %q", tt.wantCode, appCode(err))
			}
		})
	}
}

func TestVoteServiceCastMissingVoter(t *testing.T) {
	t.Parallel()

	store := newFakeVoteStore()
	store.addCandidate(testCandidate(2, 0))

	err := NewVoteService(store).Cast(context.Background(), 1, 2)

	if !errpkg.Is(err, errpkg.ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
	if got := appCode(err); got != "VOTER_NOT_FOUND" {
		t.Fatalf("expected code VOTER_NOT_FOUND, got %q", got)
	}
}

func TestVoteServiceCastMarksVoterAndCountsOnce(t *testing.T) {
	t.Parallel()

	store := newFakeVoteStore()
	store.addVoter(testVoter(1, false))
	store.addCandidate(testCandidate(2, 0))

	if err := NewVoteService(store).Cast(context.Background(), 1, 2); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	voter := store.voter(1)
	if !voter.Voted {
		t.Fatal("expected voter to be marked as voted")
	}
	if voter.CandidateID != 2 {
		t.Fatalf("expected candidate id 2, got %d", voter.CandidateID)
	}
	if got := store.candidate(2).Votes; got != 1 {
		t.Fatalf("expected 1 vote, got %d", got)
	}
}

func TestVoteServiceCastRollsBackOnFailure(t *testing.T) {
	t.Parallel()

	store := newFakeVoteStore()
	store.addVoter(testVoter(1, false))
	store.addCandidate(testCandidate(2, 5))
	store.incrementErr = errors.New("counter update failed")

	err := NewVoteService(store).Cast(context.Background(), 1, 2)

	if err == nil {
		t.Fatal("expected the failing counter update to surface")
	}
	if voter := store.voter(1); voter.Voted {
		t.Fatal("expected the voter mark to be rolled back")
	}
	if got := store.candidate(2).Votes; got != 5 {
		t.Fatalf("expected counter unchanged at 5, got %d", got)
	}
}

func TestVoteServiceCastConcurrentDuplicates(t *testing.T) {
	t.Parallel()

	const attempts = 16

	store := newFakeVoteStore()
	store.addVoter(testVoter(1, false))
	store.addCandidate(testCandidate(2, 0))

	svc := NewVoteService(store)
	var (
		wg      sync.WaitGroup
		results = make([]error, attempts)
	)
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i] = svc.Cast(context.Background(), 1, 2)
		}(i)
	}
	wg.Wait()

	successes := 0
	for _, err := range results {
		switch {
		case err == nil:
			successes++
		case errpkg.Is(err, errpkg.ErrAlreadyVoted):
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if successes != 1 {
		t.Fatalf("expected exactly 1 successful vote, got %d", successes)
	}
	if got := store.candidate(2).Votes; got != 1 {
		t.Fatalf("expected counter 1, got %d", got)
	}
}
