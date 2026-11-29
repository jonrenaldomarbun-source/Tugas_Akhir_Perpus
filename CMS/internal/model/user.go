package model

import (
	"time"

	"gorm.io/gorm"
)

// Konstanta tipe dan peran pengguna
const (
	UserTypeInternal = "internal"
	UserTypeExternal = "external"

	OAuthProviderGoogle   = "google"
	OAuthProviderFacebook = "facebook"
)

type User struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	Name            string         `gorm:"size:255;not null" json:"name"`
	Email           string         `gorm:"size:255;uniqueIndex;not null" json:"email"`
	NipKtp          string         `gorm:"size:64;index" json:"nip_ktp"`
	Password        string         `gorm:"size:255" json:"-"` // Boleh kosong untuk pengguna yang login via OAuth
	Role            string         `gorm:"size:32;default:'external'" json:"role"` // 'admin', 'librarian', 'internal', 'external'
	UserType        string         `gorm:"size:32;default:'external';index" json:"user_type"` // 'internal', 'external'
	Institution     string         `gorm:"size:255" json:"institution"`
	UnitKerja       string         `gorm:"size:255" json:"unit_kerja"`
	WhatsApp        string         `gorm:"size:32" json:"whatsapp"`
	IsEmailVerified bool           `gorm:"default:false;not null" json:"is_email_verified"`
	IsActive        bool           `gorm:"default:true;not null" json:"is_active"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}
