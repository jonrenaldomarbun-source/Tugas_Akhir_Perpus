package model

import (
	"time"

	"gorm.io/gorm"
)

type Booking struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	BookingCode    string         `gorm:"size:64;uniqueIndex;not null" json:"booking_code"`
	BookID         uint           `gorm:"not null;index" json:"book_id"`
	Book           Book           `gorm:"foreignKey:BookID" json:"book"`
	UserID         *uint          `gorm:"index" json:"user_id"`
	User           *User          `gorm:"foreignKey:UserID" json:"user,omitempty"`
	BorrowerName   string         `gorm:"size:255;not null" json:"borrower_name"`
	BorrowerPhone  string         `gorm:"size:32" json:"borrower_phone"`
	BorrowerEmail  string         `gorm:"size:255" json:"borrower_email"`
	BorrowDate     time.Time      `gorm:"not null" json:"borrow_date"`
	DueDate        time.Time      `gorm:"not null" json:"due_date"` // borrow_date + 21 hari kalender
	ReturnDate     *time.Time     `json:"return_date"`
	ReceiptNumber     string         `gorm:"size:64" json:"receipt_number"`
	ReminderSentAt    *time.Time     `json:"reminder_sent_at"`
	LastReminderStage string         `gorm:"size:32" json:"last_reminder_stage"`
	Status            string         `gorm:"size:32;default:'borrowed';index" json:"status"` // 'borrowed', 'returned', 'overdue'
	Notes          string         `gorm:"type:text" json:"notes"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

