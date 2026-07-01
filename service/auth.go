package service

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"
	errpkg "voting-system/errorspkg"
	"voting-system/middleware"
	"voting-system/models"
	"voting-system/repository"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthTokens struct {
	AccessToken           string
	AccessTokenExpiresIn  int
	RefreshToken          string
	RefreshTokenExpiresIn int
	Role                  string
}

type AuthService struct {
	repo               *repository.AuthRepository
	authMW             *middleware.AuthMiddleware
	refreshTokenExpiry time.Duration
}

func NewAuthService(repo *repository.AuthRepository, authMW *middleware.AuthMiddleware, refreshTokenExpiry time.Duration) *AuthService {
	return &AuthService{
		repo:               repo,
		authMW:             authMW,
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
	if !errors.Is(err, gorm.ErrRecordNotFound) {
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
		Role:         s.authMW.AdminRole,
		Active:       true,
	}
	return s.repo.CreateAdmin(admin)
}

func (s *AuthService) Login(email, password, userAgent, ip string) (*AuthTokens, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	admin, err := s.repo.FindAdminByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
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

func (s *AuthService) RegisterAdmin(name, email, password string) (*models.Admin, error) {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	password = strings.TrimSpace(password)

	if name == "" || email == "" || len(password) < 8 {
		return nil, errpkg.ErrInvalidInputError("name, email, and password (min 8 chars) are required")
	}

	if _, err := s.repo.FindAdminByEmail(email); err == nil {
		return nil, errpkg.ErrAlreadyExistsError("admin email already registered")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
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
		Role:         s.authMW.AdminRole,
		Active:       true,
	}
	if err := s.repo.CreateAdmin(admin); err != nil {
		return nil, errpkg.ErrAlreadyExistsError("admin email already registered")
	}
	return admin, nil
}

func (s *AuthService) ChangePassword(adminID uint, currentPassword, newPassword string) error {
	currentPassword = strings.TrimSpace(currentPassword)
	newPassword = strings.TrimSpace(newPassword)

	if len(newPassword) < 8 {
		return errpkg.ErrInvalidInputError("new password must be at least 8 characters")
	}

	admin, err := s.repo.FindAdminByID(adminID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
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
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errpkg.ErrUnauthorizedError()
		}
		return nil, err
	}
	if stored.RevokedAt != nil || time.Now().After(stored.ExpiresAt) || !stored.Admin.Active {
		return nil, errpkg.ErrUnauthorizedError()
	}

	now := time.Now()
	if err := s.repo.RevokeRefreshToken(stored.ID, now); err != nil {
		return nil, err
	}

	return s.issueTokens(&stored.Admin, userAgent, ip)
}

func (s *AuthService) issueTokens(admin *models.Admin, userAgent, ip string) (*AuthTokens, error) {
	accessToken, err := s.authMW.GenerateAccessToken(admin.ID, admin.Email, admin.Role)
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
		AccessTokenExpiresIn:  int(s.authMW.AccessTokenExpiry.Seconds()),
		RefreshToken:          rawRefresh,
		RefreshTokenExpiresIn: int(s.refreshTokenExpiry.Seconds()),
		Role:                  admin.Role,
	}, nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
