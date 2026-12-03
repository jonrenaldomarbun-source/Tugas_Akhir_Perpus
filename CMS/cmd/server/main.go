package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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

	// 4. Jalankan otomatis sidecar pengenalan wajah (jika tersedia)
	stopFaceSidecar := startFaceSidecarIfNeeded(cfg)
	defer stopFaceSidecar()

	// 5. Inisialisasi Router & Endpoints
	r := router.SetupRouter()

	srv := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: r,
	}

	go func() {
		log.Printf("[Server] Menjalankan Portal LION CMS pada http://localhost:%s ...", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[Error] Gagal menjalankan server: %v", err)
		}
	}()

	// Tunggu sinyal Ctrl+C / SIGTERM agar server & sidecar berhenti bersih
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[Server] Mematikan server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
