package repository

import (
	"errors"
	"strings"
	"time"

	"CMS/internal/model"

	"gorm.io/gorm"
)

// AuthRepository menangani seluruh operasi database autentikasi menggunakan parameterized query GORM
type AuthRepository struct {
	db *gorm.DB
}

// NewAuthRepository membuat instance AuthRepository baru
func NewAuthRepository(db *gorm.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) FindUserByEmail(email string) (*model.User, error) {
	var user model.User
	err := r.db.Where("LOWER(email) = ?", strings.ToLower(strings.TrimSpace(email))).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

func (r *AuthRepository) FindUserByID(id uint) (*model.User, error) {
	var user model.User
	err := r.db.First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

func (r *AuthRepository) CreateUser(user *model.User) error {
	return r.db.Create(user).Error
}

func (r *AuthRepository) CreateEmailVerificationToken(token *model.EmailVerificationToken) error {
	return r.db.Create(token).Error
}

func (r *AuthRepository) FindValidEmailVerificationToken(tokenHash string) (*model.EmailVerificationToken, error) {
	var token model.EmailVerificationToken
	err := r.db.Where("token_hash = ? AND used_at IS NULL AND expires_at > ?", tokenHash, time.Now()).
		First(&token).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &token, err
}

func (r *AuthRepository) VerifyUserEmailTx(tokenID, userID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		if err := tx.Model(&model.EmailVerificationToken{}).
			Where("id = ?", tokenID).
			Update("used_at", now).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.User{}).
			Where("id = ?", userID).
			Update("is_email_verified", true).Error; err != nil {
			return err
		}
		return nil
	})
}

func (r *AuthRepository) CreateRefreshToken(token *model.RefreshToken) error {
	return r.db.Create(token).Error
}

func (r *AuthRepository) FindValidRefreshToken(tokenHash string) (*model.RefreshToken, error) {
	var token model.RefreshToken
	err := r.db.Where("token_hash = ? AND revoked_at IS NULL AND expires_at > ?", tokenHash, time.Now()).
		First(&token).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &token, err
}

func (r *AuthRepository) RevokeRefreshToken(tokenHash string) error {
	now := time.Now()
	return r.db.Model(&model.RefreshToken{}).
		Where("token_hash = ? AND revoked_at IS NULL", tokenHash).
		Update("revoked_at", now).Error
}

func (r *AuthRepository) RotateRefreshTokenTx(oldTokenHash string, newToken *model.RefreshToken) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		if err := tx.Model(&model.RefreshToken{}).
			Where("token_hash = ? AND revoked_at IS NULL", oldTokenHash).
			Update("revoked_at", now).Error; err != nil {
			return err
		}
		return tx.Create(newToken).Error
	})
}

func (r *AuthRepository) CreatePasswordResetToken(token *model.PasswordResetToken) error {
	return r.db.Create(token).Error
}

func (r *AuthRepository) FindValidPasswordResetToken(tokenHash string) (*model.PasswordResetToken, error) {
	var token model.PasswordResetToken
	err := r.db.Where("token_hash = ? AND used_at IS NULL AND expires_at > ?", tokenHash, time.Now()).
		First(&token).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &token, err
}

func (r *AuthRepository) ResetPasswordTx(tokenID, userID uint, newPasswordHash string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		if err := tx.Model(&model.PasswordResetToken{}).
			Where("id = ?", tokenID).
			Update("used_at", now).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.User{}).
			Where("id = ?", userID).
			Update("password", newPasswordHash).Error; err != nil {
			return err
		}
		// Revoke seluruh refresh token aktif demi keamanan setelah reset password
		if err := tx.Model(&model.RefreshToken{}).
			Where("user_id = ? AND revoked_at IS NULL", userID).
			Update("revoked_at", now).Error; err != nil {
			return err
		}
		return nil
	})
}

// FindOAuthAccount mencari relasi akun OAuth berdasarkan provider dan provider_user_id
func (r *AuthRepository) FindOAuthAccount(provider, providerUserID string) (*model.OAuthAccount, error) {
	var acc model.OAuthAccount
	err := r.db.Where("provider = ? AND provider_user_id = ?", provider, providerUserID).First(&acc).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &acc, err
}

// CreateOAuthAccount menyimpan relasi akun OAuth baru ke pengguna
func (r *AuthRepository) CreateOAuthAccount(account *model.OAuthAccount) error {
	return r.db.Create(account).Error
}

// MarkUserEmailVerified menandai email pengguna sebagai terverifikasi (mis. saat login via OAuth)
func (r *AuthRepository) MarkUserEmailVerified(userID uint) error {
	return r.db.Model(&model.User{}).Where("id = ?", userID).Update("is_email_verified", true).Error
}

// CreateOAuthUserTx membuat pengguna eksternal baru sekaligus menautkan akun OAuth dalam satu transaksi
func (r *AuthRepository) CreateOAuthUserTx(user *model.User, provider, providerUserID string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}
		acc := &model.OAuthAccount{
			UserID:         user.ID,
			Provider:       provider,
			ProviderUserID: providerUserID,
		}
		return tx.Create(acc).Error
	})
}

