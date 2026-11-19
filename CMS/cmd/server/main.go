package main

import (
	"log"
	"net/http"

	"CMS/config"
	"CMS/database"
	"CMS/database/seeder"
	"CMS/internal/model"

	"github.com/gin-gonic/gin"
)

func main() {
	log.Println("================================================================")
	log.Println("  Portal LION CMS • BPK RI Perwakilan Provinsi Lampung          ")
	log.Println("  Library On haNd • Sistem Informasi Kepustakaan Digital v2.4   ")
	log.Println("================================================================")

	// 1. Inisialisasi Konfigurasi & Koneksi Database
	cfg := config.LoadConfig()
	db, err := config.InitDatabase()
	if err != nil {
		log.Fatalf("[Error] Gagal menginisialisasi database: %v", err)
	}

	// 2. Eksekusi AutoMigrate Schema PostgreSQL / SQLite
	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("[Error] Gagal migrasi database: %v", err)
	}

	// 3. Eksekusi Seeder Data Awal (Min. 20 Buku, 10 Sirkulasi, Admin, dll)
	if err := seeder.SeedAll(db); err != nil {
		log.Fatalf("[Error] Gagal menjalankan seeder: %v", err)
	}

	// Verifikasi Hasil Seeding di Console
	var userCount, catCount, bookCount, bookingCount, visitCount, attCount, surveyCount, archiveCount int64
	db.Model(&model.User{}).Count(&userCount)
	db.Model(&model.Category{}).Count(&catCount)
	db.Model(&model.Book{}).Count(&bookCount)
	db.Model(&model.Booking{}).Count(&bookingCount)
	db.Model(&model.VisitReservation{}).Count(&visitCount)
	db.Model(&model.Attendance{}).Count(&attCount)
	db.Model(&model.Survey{}).Count(&surveyCount)
	db.Model(&model.MonthlyArchive{}).Count(&archiveCount)

	log.Printf("[Phase 1 Status] Verifikasi Database:")
	log.Printf("  • Total Users          : %d", userCount)
	log.Printf("  • Total Kategori Resmi : %d", catCount)
	log.Printf("  • Total Buku Fisik     : %d (Syarat PRD: min. 20)", bookCount)
	log.Printf("  • Total Transaksi Pinjam: %d (Syarat PRD: min. 10)", bookingCount)
	log.Printf("  • Total Jadwal Kunjungan: %d", visitCount)
	log.Printf("  • Total Log Presensi   : %d", attCount)
	log.Printf("  • Total Rating Survei  : %d", surveyCount)
	log.Printf("  • Total Arsip Bulanan  : %d", archiveCount)

	// 4. Inisialisasi Gin Engine
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.Default()

	// Health Check Endpoint
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":      "online",
			"app":         "Portal LION CMS BPK Perwakilan Lampung",
			"version":     "2.4",
			"db_status":   "connected",
			"books_count": bookCount,
		})
	})

	log.Printf("[Server] Menjalankan server pada port %s ...", cfg.AppPort)
	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("[Error] Gagal menjalankan server: %v", err)
	}
}

