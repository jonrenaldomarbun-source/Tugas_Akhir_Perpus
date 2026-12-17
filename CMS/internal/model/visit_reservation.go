package model

import (
	"time"

	"gorm.io/gorm"
)

type VisitReservation struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	UserID          *uint          `gorm:"index" json:"user_id,omitempty"`
	InstitutionName string         `gorm:"size:255;not null" json:"institution_name"`
	PersonInCharge  string         `gorm:"size:255;not null" json:"person_in_charge"`
	Phone           string         `gorm:"size:32" json:"phone"`
	Email           string         `gorm:"size:255" json:"email"`
	TotalVisitor    int            `gorm:"default:1" json:"total_visitor"`
	VisitDate       time.Time      `gorm:"not null" json:"visit_date"`
	TimeSlot        string         `gorm:"size:64" json:"time_slot"` // e.g. "09:00 WIB", "13:30 WIB"
	RoomLocation    string         `gorm:"size:128" json:"room_location"`
	Purpose         string         `gorm:"size:255;not null" json:"purpose"`
	VisitLetterPath string         `gorm:"size:255" json:"visit_letter_path"` // Wajib ada untuk konfirmasi
	Status          string         `gorm:"size:32;default:'pending';index" json:"status"` // 'pending', 'confirmed', 'rejected'
	Notes           string         `gorm:"type:text" json:"notes"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

