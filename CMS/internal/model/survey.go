package model

import (
	"time"
)

type Survey struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	UserID          *uint     `gorm:"index" json:"user_id"`
	User            *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	VisitorName     string    `gorm:"size:255;not null" json:"visitor_name"`
	VisitorType     string    `gorm:"size:32;default:'internal'" json:"visitor_type"` // 'internal', 'external'
	RatingEmoji     int       `gorm:"not null" json:"rating_emoji"`                   // 1 (😡), 2 (😟), 3 (😐), 4 (🙂), 5 (🤩)
	FacilityScore   int       `gorm:"default:0" json:"facility_score"`
	CollectionScore int       `gorm:"default:0" json:"collection_score"`
	FeedbackText    string    `gorm:"type:text" json:"feedback_text"`
	CreatedAt       time.Time `gorm:"not null;index" json:"created_at"`
}

