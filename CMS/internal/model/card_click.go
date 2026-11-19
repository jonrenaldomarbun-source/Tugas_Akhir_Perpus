package model

type CardClick struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	CardName   string `gorm:"size:128;not null;index" json:"card_name"`
	ClickMonth string `gorm:"size:16;not null;index" json:"click_month"` // e.g. "2026-11"
	ClickCount int    `gorm:"default:1" json:"click_count"`
}

