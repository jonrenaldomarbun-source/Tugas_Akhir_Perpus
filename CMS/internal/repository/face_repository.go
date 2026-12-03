package repository

import (
	"errors"
	"time"

	"CMS/internal/model"

	"gorm.io/gorm"
)

// FaceRepository menangani operasi database biometrik wajah dan audit log
type FaceRepository struct {
	db *gorm.DB
}

func NewFaceRepository(db *gorm.DB) *FaceRepository {
	return &FaceRepository{db: db}
}

func (r *FaceRepository) FindBiometricByUserID(userID uint) (*model.UserFaceBiometric, error) {
	var bio model.UserFaceBiometric
	err := r.db.Where("user_id = ?", userID).First(&bio).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &bio, err
}

func (r *FaceRepository) FindAllActiveInternalBiometrics() ([]model.UserFaceBiometric, error) {
	var list []model.UserFaceBiometric
	err := r.db.Joins("JOIN users ON users.id = user_face_biometrics.user_id").
		Where("user_face_biometrics.is_active = ? AND users.user_type = ? AND users.is_active = ? AND users.is_email_verified = ? AND users.deleted_at IS NULL",
			true, model.UserTypeInternal, true, true).
		Preload("User").
		Find(&list).Error
	return list, err
}

func (r *FaceRepository) UpsertBiometric(bio *model.UserFaceBiometric) error {
	existing, err := r.FindBiometricByUserID(bio.UserID)
	if err != nil {
		return err
	}
	if existing == nil {
		return r.db.Create(bio).Error
	}

	bio.ID = existing.ID
	bio.CreatedAt = existing.CreatedAt
	return r.db.Save(bio).Error
}

func (r *FaceRepository) RecordFailedAttempt(userID uint, maxAttempts int, lockoutDuration time.Duration) (int, *time.Time, error) {
	var bio model.UserFaceBiometric
	if err := r.db.Where("user_id = ?", userID).First(&bio).Error; err != nil {
		return 0, nil, err
	}

	bio.FailedAttempts++
	var lockedUntil *time.Time
	if bio.FailedAttempts >= maxAttempts {
		t := time.Now().Add(lockoutDuration)
		bio.LockedUntil = &t
		lockedUntil = &t
	}
	if err := r.db.Save(&bio).Error; err != nil {
		return bio.FailedAttempts, lockedUntil, err
	}
	return bio.FailedAttempts, lockedUntil, nil
}

func (r *FaceRepository) ResetFailedAttemptsAndMarkVerified(userID uint) error {
	now := time.Now()
	return r.db.Model(&model.UserFaceBiometric{}).
		Where("user_id = ?", userID).
		Updates(map[string]interface{}{
			"failed_attempts":  0,
			"locked_until":     nil,
			"last_verified_at": now,
		}).Error
}

func (r *FaceRepository) DeleteBiometricByUserID(userID uint) (int64, error) {
	res := r.db.Unscoped().Where("user_id = ?", userID).Delete(&model.UserFaceBiometric{})
	return res.RowsAffected, res.Error
}

func (r *FaceRepository) CreateAuthLog(entry *model.BiometricAuthLog) error {
	return r.db.Create(entry).Error
}

