package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Config struct {
	AppPort       string
	AppEnv        string
	DBDriver      string
	DBHost        string
	DBPort        string
	DBUser        string
	DBPassword    string
	DBName        string
	DBSSLMode     string
	JWTSecret     string
	AdminEmail    string
	AdminPassword string
}

var AppConfig Config
var DB *gorm.DB

func LoadConfig() Config {
	_ = godotenv.Load()

	cfg := Config{
		AppPort:       getEnv("APP_PORT", "8080"),
		AppEnv:        getEnv("APP_ENV", "development"),
		DBDriver:      getEnv("DB_DRIVER", "auto"),
		DBHost:        getEnv("DB_HOST", "localhost"),
		DBPort:        getEnv("DB_PORT", "5432"),
		DBUser:        getEnv("DB_USER", "postgres"),
		DBPassword:    getEnv("DB_PASSWORD", "postgres"),
		DBName:        getEnv("DB_NAME", "lion_perpus_db"),
		DBSSLMode:     getEnv("DB_SSLMODE", "disable"),
		JWTSecret:     getEnv("JWT_SECRET", "BPK-LION-JWT-SECRET-2026-KEY-LAMPUNG"),
		AdminEmail:    getEnv("ADMIN_EMAIL", "pustaka.lampung@bpk.go.id"),
		AdminPassword: getEnv("ADMIN_PASSWORD", "BPKLampung2026!"),
	}

	AppConfig = cfg
	return cfg
}

func InitDatabase() (*gorm.DB, error) {
	LoadConfig()

	var db *gorm.DB
	var err error

	gormLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		},
	)

	// Cek preferensi driver
	if AppConfig.DBDriver == "postgres" || (AppConfig.DBDriver == "auto" && os.Getenv("DB_HOST") != "") {
		dsn := fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=Asia/Jakarta",
			AppConfig.DBHost, AppConfig.DBUser, AppConfig.DBPassword, AppConfig.DBName, AppConfig.DBPort, AppConfig.DBSSLMode,
		)
		log.Printf("[Database] Mencoba koneksi ke PostgreSQL: %s:%s/%s ...", AppConfig.DBHost, AppConfig.DBPort, AppConfig.DBName)
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger: gormLogger,
		})

		if err == nil {
			log.Println("[Database] Berhasil terhubung ke PostgreSQL.")
			DB = db
			return db, nil
		}
		log.Printf("[Database] Gagal terhubung ke PostgreSQL: %v", err)
	}

	// Fallback ke SQLite embedded (Pure Go, tanpa CGO)
	log.Println("[Database] Menggunakan SQLite embedded (lion_perpus.db) untuk pengembangan lokal...")
	db, err = gorm.Open(sqlite.Open("lion_perpus.db"), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return nil, fmt.Errorf("gagal menginisialisasi SQLite: %w", err)
	}

	log.Println("[Database] Berhasil terhubung ke database SQLite (lion_perpus.db).")
	DB = db
	return db, nil
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

