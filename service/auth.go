package service

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	errpkg "voting-system/errorspkg"
	"voting-system/models"
	"voting-system/token"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthTokens struct {
	AccessToken           string `json:"access_token"`
	AccessTokenExpiresIn  int    `json:"access_token_expires_in"`
	RefreshToken          string `json:"refresh_token"`
	RefreshTokenExpiresIn int    `json:"refresh_token_expires_in"`
	TokenType             string `json:"token_type"`
	Role                  string `json:"role"`
}

type AuthService struct {
	repo               AuthStore
	issuer             TokenIssuer
	refreshTokenExpiry time.Duration
}

func NewAuthService(repo AuthStore, issuer TokenIssuer, refreshTokenExpiry time.Duration) *AuthService {
	return &AuthService{
		repo:               repo,
		issuer:             issuer,
		refreshTokenExpiry: refreshTokenExpiry,
	}
}

func (s *AuthService) EnsureBootstrapAdmin(email, password string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	password = strings.TrimSpace(password)
	if email == "" || password == "" {
		return nil
	}

	_, err := s.repo.FindAdminByEmail(email)
	if err == nil {
		return nil
	}
	if !errors.Is(err, errpkg.ErrNotFound) {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	admin := &models.Admin{
		Email:        email,
		PasswordHash: string(hash),
		Name:         "System Admin",
		Role:         token.RoleAdmin,
		Active:       true,
	}
	return s.repo.CreateAdmin(admin)
}

func (s *AuthService) Login(email, password, userAgent, ip string) (*AuthTokens, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	admin, err := s.repo.FindAdminByEmail(email)
	if err != nil {
		if errors.Is(err, errpkg.ErrNotFound) {
			return nil, errpkg.ErrUnauthorizedError()
		}
		return nil, err
	}
	if !admin.Active {
		return nil, errpkg.ErrUnauthorizedError()
	}

	if bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password)) != nil {
		return nil, errpkg.ErrUnauthorizedError()
	}

	return s.issueTokens(admin, userAgent, ip)
}

func (s *AuthService) RegisterAdmin(name, email, password string) (*AdminPublic, error) {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	password = strings.TrimSpace(password)

	if name == "" || email == "" || len(password) < 8 {
		return nil, errpkg.ErrInvalidInputError("name, email, and password (min 8 chars) are required")
	}

	if _, err := s.repo.FindAdminByEmail(email); err == nil {
		return nil, errpkg.ErrAlreadyExistsError("admin email already registered")
	} else if !errors.Is(err, errpkg.ErrNotFound) {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	admin := &models.Admin{
		Name:         name,
		Email:        email,
		PasswordHash: string(hash),
		Role:         token.RoleAdmin,
		Active:       true,
	}
	if err := s.repo.CreateAdmin(admin); err != nil {
		// The repository reports duplicates as ALREADY_EXISTS; anything else is
		// a real failure and must not be disguised as a conflict.
		return nil, err
	}
	public := ToAdminPublic(admin)
	return &public, nil
}

func (s *AuthService) ChangePassword(adminID uint, currentPassword, newPassword string) error {
	currentPassword = strings.TrimSpace(currentPassword)
	newPassword = strings.TrimSpace(newPassword)

	if len(newPassword) < 8 {
		return errpkg.ErrInvalidInputError("new password must be at least 8 characters")
	}

	admin, err := s.repo.FindAdminByID(adminID)
	if err != nil {
		if errors.Is(err, errpkg.ErrNotFound) {
			return errpkg.ErrUnauthorizedError()
		}
		return err
	}
	if !admin.Active {
		return errpkg.ErrUnauthorizedError()
	}

	if bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(currentPassword)) != nil {
		return errpkg.ErrUnauthorizedError()
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.repo.UpdateAdminPassword(adminID, string(hash))
}

func (s *AuthService) Refresh(refreshToken, userAgent, ip string) (*AuthTokens, error) {
	if strings.TrimSpace(refreshToken) == "" {
		return nil, errpkg.ErrUnauthorizedError()
	}

	hash := hashToken(refreshToken)
	stored, err := s.repo.FindRefreshTokenByHash(hash)
	if err != nil {
		if errors.Is(err, errpkg.ErrNotFound) {
			return nil, errpkg.ErrUnauthorizedError()
		}
		return nil, err
	}
	if stored.RevokedAt != nil || time.Now().After(stored.ExpiresAt) || !stored.Admin.Active {
		return nil, errpkg.ErrUnauthorizedError()
	}

	now := time.Now()
	if err := s.repo.RevokeRefreshToken(stored.ID, now); err != nil {
		// A revoked token (or a concurrent replay) must not mint new tokens.
		if errors.Is(err, errpkg.ErrNotFound) {
			return nil, errpkg.ErrUnauthorizedError()
		}
		return nil, err
	}

	return s.issueTokens(&stored.Admin, userAgent, ip)
}

func (s *AuthService) issueTokens(admin *models.Admin, userAgent, ip string) (*AuthTokens, error) {
	accessToken, err := s.issuer.GenerateAccessToken(admin.ID, admin.Email, admin.Role)
	if err != nil {
		return nil, err
	}

	rawRefresh := uuid.NewString() + "." + uuid.NewString()
	refresh := &models.RefreshToken{
		ID:        uuid.NewString(),
		AdminID:   admin.ID,
		TokenHash: hashToken(rawRefresh),
		ExpiresAt: time.Now().Add(s.refreshTokenExpiry),
		UserAgent: userAgent,
		IP:        ip,
	}
	if err := s.repo.UpsertRefreshToken(refresh); err != nil {
		return nil, err
	}

	return &AuthTokens{
		AccessToken:           accessToken,
		AccessTokenExpiresIn:  int(s.issuer.AccessTokenTTL().Seconds()),
		RefreshToken:          rawRefresh,
		RefreshTokenExpiresIn: int(s.refreshTokenExpiry.Seconds()),
		TokenType:             "Bearer",
		Role:                  admin.Role,
	}, nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
