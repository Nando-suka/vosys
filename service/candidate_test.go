package service

import (
	"testing"

	errpkg "voting-system/errorspkg"
)

func TestCandidateServiceCreate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		cName   string
		country string
		wantErr error
	}{
		{name: "valid", cName: "Alice", country: "Indonesia"},
		{name: "name too short", cName: "A", country: "Indonesia", wantErr: errpkg.ErrInvalidInput},
		{name: "empty country", cName: "Alice", country: "  ", wantErr: errpkg.ErrInvalidInput},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc := NewCandidateService(newFakeCandidateStore())
			got, err := svc.Create(tt.cName, tt.country)
			if tt.wantErr != nil {
				if !errpkg.Is(err, tt.wantErr) {
					t.Fatalf("expected %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Name != "Alice" || got.Country != "Indonesia" {
				t.Fatalf("unexpected candidate: %+v", got)
			}
		})
	}
}

func TestCandidateServiceGetByIDNotFound(t *testing.T) {
	t.Parallel()
	_, err := NewCandidateService(newFakeCandidateStore()).GetByID(99)
	if !errpkg.Is(err, errpkg.ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestCandidateServiceDeleteNotFound(t *testing.T) {
	t.Parallel()
	err := NewCandidateService(newFakeCandidateStore()).Delete(99)
	if !errpkg.Is(err, errpkg.ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}
