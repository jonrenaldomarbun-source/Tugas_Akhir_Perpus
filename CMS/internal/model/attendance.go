package model

import (
	"time"
)

type Attendance struct {
	ID                 uint      `gorm:"primaryKey" json:"id"`
	UserID             *uint     `gorm:"index" json:"user_id"`
	User               *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	VisitorName        string    `gorm:"size:255;not null" json:"visitor_name"`
	VisitorType        string    `gorm:"size:32;default:'internal'" json:"visitor_type"` // 'internal', 'external'
	NipNik             string    `gorm:"size:64" json:"nip_nik"`
	Institution        string    `gorm:"size:255" json:"institution"`
	VerificationMethod string    `gorm:"size:64;default:'manual'" json:"verification_method"` // 'face_recognition', 'manual', 'qr_code'
	GateLocation       string    `gorm:"size:128" json:"gate_location"`
	CheckinTime        time.Time `gorm:"not null;index" json:"checkin_time"`
	CreatedAt          time.Time `json:"created_at"`
}

