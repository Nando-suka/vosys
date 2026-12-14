package service

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	errpkg "voting-system/errorspkg"
	"voting-system/models"

	"golang.org/x/crypto/bcrypt"
)

func TestAuthServiceRegisterAdmin(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		admin    string
		email    string
		password string
		seed     bool
		wantErr  error
	}{
		{name: "valid", admin: "Ops", email: "ops@voting.local", password: "securepass"},
		{name: "short password", admin: "Ops", email: "ops@voting.local", password: "short", wantErr: errpkg.ErrInvalidInput},
		{name: "missing name", admin: "  ", email: "ops@voting.local", password: "securepass", wantErr: errpkg.ErrInvalidInput},
		{name: "duplicate email", admin: "Ops", email: "dup@voting.local", password: "securepass", seed: true, wantErr: errpkg.ErrAlreadyExists},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			store := newFakeAuthStore()
			svc := NewAuthService(store, fakeIssuer{}, time.Hour)
			if tt.seed {
				if _, err := svc.RegisterAdmin("Seed", tt.email, "securepass"); err != nil {
					t.Fatalf("seed admin: %v", err)
				}
			}

			got, err := svc.RegisterAdmin(tt.admin, tt.email, tt.password)
			if tt.wantErr != nil {
				if !errpkg.Is(err, tt.wantErr) {
					t.Fatalf("expected %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			raw, err := json.Marshal(got)
			if err != nil {
				t.Fatalf("marshal public admin: %v", err)
			}
			if strings.Contains(string(raw), "password") {
				t.Fatalf("public admin JSON must not include password fields: %s", raw)
			}
			if tt.name == "valid" && got.Email != "ops@voting.local" {
				t.Fatalf("unexpected email %q", got.Email)
			}
		})
	}
}

func TestAuthServiceLogin(t *testing.T) {
	t.Parallel()

	hash, err := bcrypt.GenerateFromPassword([]byte("admin1234"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}

	store := newFakeAuthStore()
	admin := &models.Admin{
		Email:        "admin@voting.local",
		PasswordHash: string(hash),
		Name:         "Admin",
		Role:         "admin",
		Active:       true,
	}
	if err := store.CreateAdmin(admin); err != nil {
		t.Fatal(err)
	}

	svc := NewAuthService(store, fakeIssuer{}, time.Hour)

	t.Run("success", func(t *testing.T) {
		tokens, err := svc.Login("admin@voting.local", "admin1234", "test", "127.0.0.1")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if tokens.AccessToken == "" || tokens.RefreshToken == "" {
			t.Fatalf("expected tokens, got %+v", tokens)
		}
	})

	t.Run("bad password", func(t *testing.T) {
		_, err := svc.Login("admin@voting.local", "wrong", "test", "127.0.0.1")
		if !errpkg.Is(err, errpkg.ErrUnauthorized) {
			t.Fatalf("expected unauthorized, got %v", err)
		}
	})

	t.Run("unknown email", func(t *testing.T) {
		_, err := svc.Login("missing@voting.local", "admin1234", "test", "127.0.0.1")
		if !errpkg.Is(err, errpkg.ErrUnauthorized) {
			t.Fatalf("expected unauthorized, got %v", err)
		}
	})
}
