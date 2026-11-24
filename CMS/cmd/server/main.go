package main

import (
	"log"

	"CMS/config"
	"CMS/database"
	"CMS/database/seeder"
	"CMS/internal/router"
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

	// 2. Eksekusi AutoMigrate Schema
	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("[Error] Gagal migrasi database: %v", err)
	}

	// 3. Eksekusi Seeder Data Awal (Min. 20 Buku, 10 Sirkulasi, Admin)
	if err := seeder.SeedAll(db); err != nil {
		log.Fatalf("[Error] Gagal menjalankan seeder: %v", err)
	}

	// 4. Inisialisasi Router & Endpoints
	r := router.SetupRouter()

	log.Printf("[Server] Menjalankan Portal LION CMS pada http://localhost:%s ...", cfg.AppPort)
	log.Println("Server berjalan di http://localhost:8080")
	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("[Error] Gagal menjalankan server: %v", err)
	}
}
