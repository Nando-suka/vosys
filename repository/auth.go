package repository

import (
	"errors"
	"time"

	errpkg "voting-system/errorspkg"
	"voting-system/models"

	"gorm.io/gorm"
)

type AuthRepository struct {
	db *gorm.DB
}

func NewAuthRepository(db *gorm.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) FindAdminByEmail(email string) (*models.Admin, error) {
	var admin models.Admin
	if err := r.db.Where("email = ?", email).First(&admin).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errpkg.ErrAdminNotFound(email)
		}
		return nil, err
	}
	return &admin, nil
}

func (r *AuthRepository) FindAdminByID(id uint) (*models.Admin, error) {
	var admin models.Admin
	if err := r.db.First(&admin, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errpkg.ErrAdminNotFound(id)
		}
		return nil, err
	}
	return &admin, nil
}

// CreateAdmin reports a duplicate email as a conflict and leaves every other
// failure intact so an outage is not disguised as "already registered".
func (r *AuthRepository) CreateAdmin(admin *models.Admin) error {
	err := r.db.Create(admin).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return errpkg.ErrAlreadyExistsError("admin email already registered")
		}
		return err
	}
	return nil
}

func (r *AuthRepository) UpdateAdminPassword(adminID uint, passwordHash string) error {
	return r.db.Model(&models.Admin{}).Where("id = ?", adminID).Update("password_hash", passwordHash).Error
}

func (r *AuthRepository) UpsertRefreshToken(token *models.RefreshToken) error {
	return r.db.Save(token).Error
}

func (r *AuthRepository) FindRefreshTokenByHash(hash string) (*models.RefreshToken, error) {
	var token models.RefreshToken
	if err := r.db.Preload("Admin").Where("token_hash = ?", hash).First(&token).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errpkg.ErrRefreshTokenNotFound("hash")
		}
		return nil, err
	}
	return &token, nil
}

// RevokeRefreshToken only succeeds for a token that is still active. A zero
// rows-affected result means the token was already revoked, which lets the
// service reject a replayed refresh token instead of minting a second pair.
func (r *AuthRepository) RevokeRefreshToken(id string, now time.Time) error {
	res := r.db.Model(&models.RefreshToken{}).
		Where("id = ? AND revoked_at IS NULL", id).
		Update("revoked_at", now)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errpkg.ErrRefreshTokenNotFound(id)
	}
	return nil
}
