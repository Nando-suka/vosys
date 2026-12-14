package token

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestIssuerRoundTrip(t *testing.T) {
	t.Parallel()
	issuer := NewIssuer("test-secret", 15*time.Minute)

	raw, err := issuer.GenerateAccessToken(7, "admin@voting.local", RoleAdmin)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	claims, err := issuer.ParseAccessToken(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.UserID != 7 || claims.Email != "admin@voting.local" || claims.Role != RoleAdmin {
		t.Fatalf("unexpected claims: %+v", claims)
	}
	if claims.TokenType != TokenTypeAccess {
		t.Fatalf("expected access token type, got %q", claims.TokenType)
	}
}

func TestIssuerRejectsWrongAlg(t *testing.T) {
	t.Parallel()
	secret := []byte("test-secret")
	issuer := NewIssuer(string(secret), time.Minute)

	claims := Claims{
		UserID:    1,
		Email:     "admin@voting.local",
		Role:      RoleAdmin,
		TokenType: TokenTypeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
		},
	}
	raw, err := jwt.NewWithClaims(jwt.SigningMethodHS384, claims).SignedString(secret)
	if err != nil {
		t.Fatalf("sign hs384: %v", err)
	}

	if _, err := issuer.ParseAccessToken(raw); err == nil {
		t.Fatal("expected signing method rejection")
	}
}

func TestIssuerRejectsWrongType(t *testing.T) {
	t.Parallel()
	issuer := NewIssuer("test-secret", time.Minute)
	claims := Claims{
		UserID:    1,
		TokenType: "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
		},
	}
	raw, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := issuer.ParseAccessToken(raw); err == nil {
		t.Fatal("expected token type rejection")
	}
}
