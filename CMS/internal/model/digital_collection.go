package model

import (
	"time"

	"gorm.io/gorm"
)

type DigitalCollection struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	CategoryID     uint           `gorm:"not null;index" json:"category_id"`
	Category       Category       `gorm:"foreignKey:CategoryID" json:"category"`
	CollectionType string         `gorm:"size:64;default:'lhp'" json:"collection_type"`
	Title          string         `gorm:"size:255;not null" json:"title"`
	RegNumber      string         `gorm:"size:128" json:"reg_number"` // e.g. Reg: LHP-2025/LKPD-LPG/04
	Author         string         `gorm:"size:255" json:"author"`
	Synopsis       string         `gorm:"type:text" json:"synopsis"`
	FilePath       string         `gorm:"type:text" json:"file_path"`
	CoverThumbnail string         `gorm:"type:text" json:"cover_thumbnail"`
	FileSize       string         `gorm:"size:32" json:"file_size"` // e.g. 24.6 MB
	PageCount      int            `gorm:"default:0" json:"page_count"`
	DownloadCount  int            `gorm:"default:0" json:"download_count"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

