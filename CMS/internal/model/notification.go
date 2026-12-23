package model

import "time"

// Notification menyimpan pesan pengingat peminjaman & info sirkulasi untuk pengguna internal di APK
type Notification struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	UserID        uint       `gorm:"not null;index" json:"user_id"`
	BookingID     *uint      `gorm:"index" json:"booking_id,omitempty"`
	ReminderStage string     `gorm:"size:32;index" json:"reminder_stage"` // 'h3', 'h1', 'overdue', 'returned', 'manual'
	Title         string     `gorm:"size:255;not null" json:"title"`
	Message       string     `gorm:"type:text;not null" json:"message"`
	IsRead        bool       `gorm:"default:false;index" json:"is_read"`
	ReadAt        *time.Time `json:"read_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

