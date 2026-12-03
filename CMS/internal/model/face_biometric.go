package model

import "time"

// UserFaceBiometric menyimpan template embedding wajah terenkripsi milik user (bukan foto asli)
type UserFaceBiometric struct {
	ID                 uint       `gorm:"primaryKey" json:"id"`
	UserID             uint       `gorm:"not null;uniqueIndex" json:"user_id"`
	User               User       `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
	EncryptedEmbedding string     `gorm:"type:text;not null" json:"-"`
	KeyVersion         int        `gorm:"default:1;not null" json:"key_version"`
	SampleCount        int        `gorm:"default:3;not null" json:"sample_count"`
	ConsentGivenAt     time.Time  `gorm:"not null" json:"consent_given_at"`
	ConsentVersion     string     `gorm:"size:32;not null" json:"consent_version"`
	IsActive           bool       `gorm:"default:true;not null" json:"is_active"`
	FailedAttempts     int        `gorm:"default:0;not null" json:"failed_attempts"`
	LockedUntil        *time.Time `json:"locked_until,omitempty"`
	LastVerifiedAt     *time.Time `json:"last_verified_at,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

// BiometricAuthLog mencatat audit trail setiap aktivitas pendaftaran, login, dan penghapusan biometrik
type BiometricAuthLog struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	UserID          *uint     `gorm:"index" json:"user_id,omitempty"`
	Email           string    `gorm:"size:255;index" json:"email"`
	Action          string    `gorm:"size:32;not null;index" json:"action"` // 'enroll', 'login', 'delete', 'lockout'
	Status          string    `gorm:"size:32;not null" json:"status"`       // 'success', 'failed'
	SimilarityScore float64   `gorm:"default:0" json:"similarity_score"`
	LivenessPassed  bool      `gorm:"default:false" json:"liveness_passed"`
	FailureReason   string    `gorm:"size:255" json:"failure_reason,omitempty"`
	IPAddress       string    `gorm:"size:64" json:"ip_address"`
	UserAgent       string    `gorm:"size:512" json:"user_agent"`
	CreatedAt       time.Time `gorm:"index" json:"created_at"`
}

