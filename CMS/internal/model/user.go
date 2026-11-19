package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"size:255;not null" json:"name"`
	Email       string         `gorm:"size:255;uniqueIndex;not null" json:"email"`
	NipKtp      string         `gorm:"size:64;uniqueIndex;not null" json:"nip_ktp"`
	Password    string         `gorm:"size:255;not null" json:"-"`
	Role        string         `gorm:"size:32;default:'external'" json:"role"` // 'admin', 'librarian', 'internal', 'external'
	Institution string         `gorm:"size:255" json:"institution"`
	WhatsApp    string         `gorm:"size:32" json:"whatsapp"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

