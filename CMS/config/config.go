package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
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
	AppBaseURL    string
	FrontendURL   string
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

	// Konfigurasi Sistem Autentikasi (Internal & Eksternal)
	InternalEmailDomain  string
	JWTAccessSecret      string
	JWTRefreshSecret     string
	JWTAccessTTL         time.Duration
	JWTRefreshTTL        time.Duration
	EmailVerificationTTL time.Duration
	PasswordResetTTL     time.Duration

	// Konfigurasi SMTP Email
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
	SMTPFrom     string

	// Konfigurasi OAuth 2.0 (Google & Facebook)
	GoogleClientID       string
	GoogleClientSecret   string
	GoogleRedirectURL    string
	FacebookClientID     string
	FacebookClientSecret string
	FacebookRedirectURL  string

	// Keamanan (CORS & Rate Limiting)
	CORSAllowedOrigins []string
	RateLimitMax       int
	RateLimitWindow    time.Duration

	// Konfigurasi Pengenalan Wajah (Biometrik)
	BiometricEncryptionKey string
	FaceServiceURL         string
	FaceServiceAPIKey      string
	FaceAutoStart          bool
	FaceMatchThreshold     float64
	FaceMaxFailedAttempts  int
	FaceLockoutDuration    time.Duration
	FaceChallengeTTL       time.Duration
}

var AppConfig Config
var DB *gorm.DB

func LoadConfig() Config {
	_ = godotenv.Load()

	jwtSecret := getEnv("JWT_SECRET", "BPK-LION-JWT-SECRET-2026-KEY-LAMPUNG")

	internalDomain := strings.ToLower(strings.TrimSpace(getEnv("INTERNAL_EMAIL_DOMAIN", "@bpk.go.id")))
	if internalDomain != "" && !strings.HasPrefix(internalDomain, "@") {
		internalDomain = "@" + internalDomain
	}

	rawOrigins := getEnv("CORS_ALLOWED_ORIGINS", "*")
	var origins []string
	for _, o := range strings.Split(rawOrigins, ",") {
		if trimmed := strings.TrimSpace(o); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	cfg := Config{
		AppPort:       getEnv("PORT", getEnv("APP_PORT", "8080")),
		AppEnv:        getEnv("APP_ENV", "development"),
		AppBaseURL:    strings.TrimRight(getEnv("APP_BASE_URL", "http://localhost:8080"), "/"),
		FrontendURL:   strings.TrimRight(getEnv("FRONTEND_URL", "http://localhost:3000"), "/"),
		DBDriver:      getEnv("DB_DRIVER", "auto"),
		DBHost:        getEnv("DB_HOST", "localhost"),
		DBPort:        getEnv("DB_PORT", "5432"),
		DBUser:        getEnv("DB_USER", "postgres"),
		DBPassword:    getEnv("DB_PASSWORD", "postgres"),
		DBName:        getEnv("DB_NAME", "lion_perpus_db"),
		DBSSLMode:     getEnv("DB_SSLMODE", "disable"),
		JWTSecret:     jwtSecret,
		AdminEmail:    getEnv("ADMIN_EMAIL", "admin@bpk.go.id"),
		AdminPassword: getEnv("ADMIN_PASSWORD", "admin123"),

		InternalEmailDomain:  internalDomain,
		JWTAccessSecret:      getEnv("JWT_ACCESS_SECRET", jwtSecret),
		JWTRefreshSecret:     getEnv("JWT_REFRESH_SECRET", jwtSecret+"-REFRESH"),
		JWTAccessTTL:         time.Duration(getEnvInt("JWT_ACCESS_TTL_MINUTES", 15)) * time.Minute,
		JWTRefreshTTL:        time.Duration(getEnvInt("JWT_REFRESH_TTL_DAYS", 7)) * 24 * time.Hour,
		EmailVerificationTTL: time.Duration(getEnvInt("EMAIL_VERIFICATION_TTL_MINUTES", 60)) * time.Minute,
		PasswordResetTTL:     time.Duration(getEnvInt("PASSWORD_RESET_TTL_MINUTES", 30)) * time.Minute,

		SMTPHost:     getEnv("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort:     getEnvInt("SMTP_PORT", 587),
		SMTPUser:     getEnv("SMTP_USER", ""),
		SMTPPassword: getEnv("SMTP_PASSWORD", ""),
		SMTPFrom:     getEnv("SMTP_FROM", "Perpustakaan BPK RI Perwakilan Lampung <pustaka.lampung@bpk.go.id>"),

		GoogleClientID:       getEnv("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret:   getEnv("GOOGLE_CLIENT_SECRET", ""),
		GoogleRedirectURL:    getEnv("GOOGLE_REDIRECT_URL", "http://localhost:8080/api/v1/external/auth/google/callback"),
		FacebookClientID:     getEnv("FACEBOOK_CLIENT_ID", ""),
		FacebookClientSecret: getEnv("FACEBOOK_CLIENT_SECRET", ""),
		FacebookRedirectURL:  getEnv("FACEBOOK_REDIRECT_URL", "http://localhost:8080/api/v1/external/auth/facebook/callback"),

		CORSAllowedOrigins: origins,
		RateLimitMax:       getEnvInt("RATE_LIMIT_MAX_REQUESTS", 10),
		RateLimitWindow:    time.Duration(getEnvInt("RATE_LIMIT_WINDOW_SECONDS", 60)) * time.Second,

		BiometricEncryptionKey: getEnv("BIOMETRIC_ENCRYPTION_KEY", jwtSecret+"-BIOMETRIC-AES256"),
		FaceServiceURL:         strings.TrimRight(getEnv("FACE_SERVICE_URL", "http://localhost:8001"), "/"),
		FaceServiceAPIKey:      getEnv("FACE_SERVICE_API_KEY", "LION-FACE-INTERNAL-KEY-2026"),
		FaceAutoStart:          strings.ToLower(getEnv("FACE_AUTO_START", "true")) != "false",
		FaceMatchThreshold:     getEnvFloat("FACE_MATCH_THRESHOLD", 0.45),
		FaceMaxFailedAttempts:  getEnvInt("FACE_MAX_FAILED_ATTEMPTS", 5),
		FaceLockoutDuration:    time.Duration(getEnvInt("FACE_LOCKOUT_MINUTES", 15)) * time.Minute,
		FaceChallengeTTL:       time.Duration(getEnvInt("FACE_CHALLENGE_TTL_SECONDS", 120)) * time.Second,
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

	// Cek preferensi driver (mendukung DATABASE_URL / POSTGRES_URL untuk cloud Postgres seperti Vercel/Neon/Supabase)
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		databaseURL = strings.TrimSpace(os.Getenv("POSTGRES_URL"))
	}

	if databaseURL != "" || AppConfig.DBDriver == "postgres" || (AppConfig.DBDriver == "auto" && os.Getenv("DB_HOST") != "") {
		dsn := databaseURL
		if dsn == "" {
			dsn = fmt.Sprintf(
				"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=Asia/Jakarta",
				AppConfig.DBHost, AppConfig.DBUser, AppConfig.DBPassword, AppConfig.DBName, AppConfig.DBPort, AppConfig.DBSSLMode,
			)
			log.Printf("[Database] Mencoba koneksi ke PostgreSQL: %s:%s/%s ...", AppConfig.DBHost, AppConfig.DBPort, AppConfig.DBName)
		} else {
			log.Println("[Database] Mencoba koneksi ke PostgreSQL via DATABASE_URL/POSTGRES_URL ...")
		}

		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger: gormLogger,
		})

		if err == nil {
			log.Println("[Database] Berhasil terhubung ke PostgreSQL.")
			DB = db
			return db, nil
		}
		log.Printf("[Database] Gagal terhubung ke PostgreSQL: %v", err)
		if AppConfig.DBDriver == "postgres" || databaseURL != "" {
			return nil, fmt.Errorf("gagal terhubung ke PostgreSQL: %w", err)
		}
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

func getEnvInt(key string, defaultVal int) int {
	valStr := strings.TrimSpace(os.Getenv(key))
	if valStr == "" {
		return defaultVal
	}
	val, err := strconv.Atoi(valStr)
	if err != nil {
		return defaultVal
	}
	return val
}

func getEnvFloat(key string, defaultVal float64) float64 {
	valStr := strings.TrimSpace(os.Getenv(key))
	if valStr == "" {
		return defaultVal
	}
	val, err := strconv.ParseFloat(valStr, 64)
	if err != nil {
		return defaultVal
	}
	return val
}
