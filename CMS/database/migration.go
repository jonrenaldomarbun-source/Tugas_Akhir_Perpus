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
	return nil
}

