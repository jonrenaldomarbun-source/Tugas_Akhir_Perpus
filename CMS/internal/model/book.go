package model

import (
	"time"

	"gorm.io/gorm"
)

type Book struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	CategoryID     uint           `gorm:"not null;index" json:"category_id"`
	Category       Category       `gorm:"foreignKey:CategoryID" json:"category"`
	CollectionType string         `gorm:"size:64;default:'buku_tercetak'" json:"collection_type"` // 'buku_tercetak', 'majalah', 'buletin', 'jurnal', 'lhp', 'lainnya'
	Title          string         `gorm:"size:255;not null;index" json:"title"`
	ISBN           string         `gorm:"size:64" json:"isbn"`
	Author         string         `gorm:"size:255;not null" json:"author"`
	Publisher      string         `gorm:"size:255" json:"publisher"`
	PublishYear    string         `gorm:"size:10" json:"publish_year"`
	Edition        string         `gorm:"size:128" json:"edition"`
	Language       string         `gorm:"size:64;default:'Indonesia'" json:"language"`
	PhysicalDesc   string         `gorm:"size:255" json:"physical_desc"`
	DdcCode        string         `gorm:"size:64;index" json:"ddc_code"` // Call Number (DDC)
	BmnCode        string         `gorm:"size:64;index" json:"bmn_code"` // Kode Inventaris BMN
	Synopsis       string         `gorm:"type:text" json:"synopsis"`
	StockTotal     int            `gorm:"default:1" json:"stock_total"`
	StockAvailable int            `gorm:"default:1" json:"stock_available"`
	ShelfLocation  string         `gorm:"size:128" json:"shelf_location"`
	CoverURL       string         `gorm:"type:text" json:"cover_url"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

