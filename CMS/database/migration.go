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
		&model.OAuthAccount{},
		&model.RefreshToken{},
		&model.EmailVerificationToken{},
		&model.PasswordResetToken{},
		&model.UserFaceBiometric{},
		&model.BiometricAuthLog{},
		&model.Category{},
		&model.Book{},
		&model.DigitalCollection{},
		&model.Booking{},
		&model.Notification{},
		&model.VisitReservation{},
		&model.Attendance{},
		&model.Survey{},
		&model.MonthlyArchive{},
		&model.CardClick{},
	)
	if err != nil {
		return err
	}

	// Hapus unique index/constraint lama pada users.nip_ktp agar pengguna eksternal (tanpa NIP) bisa mendaftar tanpa bentrok string kosong
	db.Exec("DROP INDEX IF EXISTS idx_users_nip_ktp")
	db.Exec("DROP INDEX IF EXISTS uni_users_nip_ktp")
	if db.Dialector.Name() == "postgres" {
		db.Exec("ALTER TABLE IF EXISTS users DROP CONSTRAINT IF EXISTS uni_users_nip_ktp")
		db.Exec("ALTER TABLE IF EXISTS users DROP CONSTRAINT IF EXISTS users_nip_ktp_key")
	}

	log.Println("[Migration] Seluruh skema tabel berhasil dimigrasi.")

	// Backfill nilai default untuk data buku fisik agar tampilan tabel lengkap
	db.Model(&model.Book{}).Where("language IS NULL OR language = ''").Update("language", "Indonesia")
	db.Model(&model.Book{}).Where("edition IS NULL OR edition = ''").Update("edition", "Cetakan ke-1")
	db.Model(&model.Book{}).Where("physical_desc IS NULL OR physical_desc = ''").Update("physical_desc", "280 Halaman ; 24 cm.")
	db.Model(&model.Book{}).Where("isbn IS NULL OR isbn = ''").Update("isbn", "978-602-446-2026")

	// Backfill user lama/seeded agar tetap terverifikasi dan aktif
	db.Model(&model.User{}).Where("role IN ? AND is_email_verified = ?", []string{"admin", "librarian", "internal"}, false).
		Updates(map[string]interface{}{
			"is_email_verified": true,
			"is_active":         true,
			"user_type":         model.UserTypeInternal,
		})

	return nil
}
