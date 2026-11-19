package model

import (
	"time"
)

type MonthlyArchive struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	PeriodMonth     string    `gorm:"size:16;uniqueIndex;not null" json:"period_month"` // e.g. "2026-10"
	PeriodLabel     string    `gorm:"size:64;not null" json:"period_label"`             // e.g. "Oktober 2026"
	TotalActivities int       `gorm:"default:0" json:"total_activities"`
	Status          string    `gorm:"size:32;default:'Tersimpan'" json:"status"`
	FilePath        string    `gorm:"size:255" json:"file_path"`
	ArchivedAt      time.Time `json:"archived_at"`
}

