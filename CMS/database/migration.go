package database

import (
	"log"

	"CMS/internal/model"

	"gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) error {
	log.Println("[Migration] Menjalankan AutoMigrate skema tabel...")

	err := db.AutoMigrate(
		&model.User{},
		&model.Category{},
		&model.Book{},
		&model.DigitalCollection{},
		&model.Booking{},
		&model.VisitReservation{},
		&model.Attendance{},
		&model.Survey{},
		&model.MonthlyArchive{},
		&model.CardClick{},
	)
	if err != nil {
		return err
	}

	log.Println("[Migration] Seluruh skema tabel berhasil dimigrasi.")

	// Backfill nilai default untuk data buku fisik agar tampilan tabel lengkap
	db.Model(&model.Book{}).Where("language IS NULL OR language = ''").Update("language", "Indonesia")
	db.Model(&model.Book{}).Where("edition IS NULL OR edition = ''").Update("edition", "Cetakan ke-1")
	db.Model(&model.Book{}).Where("physical_desc IS NULL OR physical_desc = ''").Update("physical_desc", "280 Halaman ; 24 cm.")
	db.Model(&model.Book{}).Where("isbn IS NULL OR isbn = ''").Update("isbn", "978-602-446-2026")

	return nil
}

