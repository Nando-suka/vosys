package service

import (
	"errors"
	"testing"

	errpkg "voting-system/errorspkg"
)

func TestVoterServiceCreate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		voterName string
		email     string
		seedEmail string
		wantErr   error
	}{
		{name: "valid", voterName: "Budi", email: "budi@example.com"},
		{name: "trims and lowercases email", voterName: "  Budi  ", email: "  Budi@Example.COM  "},
		{name: "name too short", voterName: "A", email: "a@example.com", wantErr: errpkg.ErrInvalidInput},
		{name: "empty email", voterName: "Budi", email: "   ", wantErr: errpkg.ErrInvalidInput},
		{name: "duplicate email", voterName: "Cici", email: "dup@example.com", seedEmail: "dup@example.com", wantErr: errpkg.ErrAlreadyExists},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			store := newFakeVoterStore()
			if tt.seedEmail != "" {
				if _, err := NewVoterService(store).Create("Seed", tt.seedEmail); err != nil {
					t.Fatalf("seed voter: %v", err)
				}
			}

			voter, err := NewVoterService(store).Create(tt.voterName, tt.email)
			if tt.wantErr != nil {
				if !errpkg.Is(err, tt.wantErr) {
					t.Fatalf("expected %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if voter.ID == 0 {
				t.Fatal("expected assigned id")
			}
			if voter.Email != "budi@example.com" && tt.name == "trims and lowercases email" {
				t.Fatalf("expected normalized email, got %q", voter.Email)
			}
		})
	}
}

func TestVoterServiceCreateKeepsStoreFailures(t *testing.T) {
	t.Parallel()

	store := newFakeVoterStore()
	store.createErr = errors.New("connection reset")

	_, err := NewVoterService(store).Create("Budi", "budi@example.com")

	if err == nil {
		t.Fatal("expected the store failure to surface")
	}
	if errpkg.Is(err, errpkg.ErrInvalidInput) || errpkg.Is(err, errpkg.ErrAlreadyExists) {
		t.Fatalf("store failure was disguised as a client error: %v", err)
	}
}
