package service

import (
	"net/http"
	"testing"
	"time"

	"CMS/config"
	"CMS/internal/dto"
	"CMS/internal/model"
	"CMS/internal/repository"
	"CMS/internal/utils"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupTestAuthService(t *testing.T) (*AuthService, *gorm.DB) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("gagal membuka sqlite in-memory: %v", err)
	}

	if err := db.AutoMigrate(
		&model.User{},
		&model.OAuthAccount{},
		&model.RefreshToken{},
		&model.EmailVerificationToken{},
		&model.PasswordResetToken{},
	); err != nil {
		t.Fatalf("gagal migrasi tabel test: %v", err)
	}

	config.AppConfig = config.Config{
		InternalEmailDomain:  "@bpk.go.id",
		JWTAccessSecret:      "test-access-secret-123",
		JWTRefreshSecret:     "test-refresh-secret-456",
		JWTAccessTTL:         15 * time.Minute,
		JWTRefreshTTL:        7 * 24 * time.Hour,
		EmailVerificationTTL: 60 * time.Minute,
		PasswordResetTTL:     30 * time.Minute,
	}

	repo := repository.NewAuthRepository(db)
	return NewAuthService(repo), db
}

func TestLoginInternal(t *testing.T) {
	svc, db := setupTestAuthService(t)

	hashedPwd, err := utils.HashPassword("Rahasia123")
	if err != nil {
		t.Fatalf("gagal hash password: %v", err)
	}

	// Seed 1: Pegawai internal terverifikasi dan aktif
	verifiedUser := &model.User{
		Name:            "Budi Pegawai",
		Email:           "budi@bpk.go.id",
		NipKtp:          "199001012020011001",
		Password:        hashedPwd,
		Role:            model.UserTypeInternal,
		UserType:        model.UserTypeInternal,
		UnitKerja:       "Subbagian Umum",
		IsEmailVerified: true,
		IsActive:        true,
	}
	if err := db.Create(verifiedUser).Error; err != nil {
		t.Fatalf("gagal seed verifiedUser: %v", err)
	}

	// Seed 2: Pegawai internal belum verifikasi email
	unverifiedUser := &model.User{
		Name:            "Siti Belum Verif",
		Email:           "siti@bpk.go.id",
		NipKtp:          "199202022021012002",
		Password:        hashedPwd,
		Role:            model.UserTypeInternal,
		UserType:        model.UserTypeInternal,
		IsEmailVerified: false,
		IsActive:        true,
	}
	if err := db.Create(unverifiedUser).Error; err != nil {
		t.Fatalf("gagal seed unverifiedUser: %v", err)
	}

	// Seed 3: Pegawai internal nonaktif
	inactiveUser := &model.User{
		Name:            "Andi Nonaktif",
		Email:           "andi@bpk.go.id",
		NipKtp:          "198803032015011003",
		Password:        hashedPwd,
		Role:            model.UserTypeInternal,
		UserType:        model.UserTypeInternal,
		IsEmailVerified: true,
		IsActive:        false,
	}
	if err := db.Create(inactiveUser).Error; err != nil {
		t.Fatalf("gagal seed inactiveUser: %v", err)
	}
	// Pastikan is_active=false tersimpan (mengatasi default:true GORM)
	db.Model(inactiveUser).Update("is_active", false)

	// Seed 4: Pengguna eksternal mencoba login lewat endpoint internal
	externalUser := &model.User{
		Name:            "Publik Eksternal",
		Email:           "publik@gmail.com",
		Password:        hashedPwd,
		Role:            model.UserTypeExternal,
		UserType:        model.UserTypeExternal,
		IsEmailVerified: true,
		IsActive:        true,
	}
	if err := db.Create(externalUser).Error; err != nil {
		t.Fatalf("gagal seed externalUser: %v", err)
	}

	t.Run("berhasil login internal yang terverifikasi dan aktif", func(t *testing.T) {
		resp, svcErr := svc.LoginInternal(dto.InternalLoginRequest{
			Email:    "budi@bpk.go.id",
			Password: "Rahasia123",
		})
		if svcErr != nil {
			t.Fatalf("expected nil error, got %+v", svcErr)
		}
		if resp.AccessToken == "" || resp.RefreshToken == "" {
			t.Errorf("expected access_token and refresh_token to be non-empty")
		}
		if resp.TokenType != "Bearer" {
			t.Errorf("expected TokenType Bearer, got %q", resp.TokenType)
		}
		if resp.User == nil || resp.User.Email != "budi@bpk.go.id" {
			t.Errorf("unexpected user in response: %+v", resp.User)
		}
	})

	t.Run("gagal dengan pesan generik jika password salah", func(t *testing.T) {
		_, svcErr := svc.LoginInternal(dto.InternalLoginRequest{
			Email:    "budi@bpk.go.id",
			Password: "SalahPassword1",
		})
		if svcErr == nil || svcErr.StatusCode != http.StatusUnauthorized || svcErr.Message != "Email atau password salah" {
			t.Errorf("expected 401 generic error, got %+v", svcErr)
		}
	})

	t.Run("gagal dengan pesan generik jika email bukan domain internal", func(t *testing.T) {
		_, svcErr := svc.LoginInternal(dto.InternalLoginRequest{
			Email:    "publik@gmail.com",
			Password: "Rahasia123",
		})
		if svcErr == nil || svcErr.StatusCode != http.StatusUnauthorized || svcErr.Message != "Email atau password salah" {
			t.Errorf("expected 401 generic error for external domain, got %+v", svcErr)
		}
	})

	t.Run("gagal dengan 403 jika email belum diverifikasi", func(t *testing.T) {
		_, svcErr := svc.LoginInternal(dto.InternalLoginRequest{
			Email:    "siti@bpk.go.id",
			Password: "Rahasia123",
		})
		if svcErr == nil || svcErr.StatusCode != http.StatusForbidden {
			t.Errorf("expected 403 Forbidden for unverified email, got %+v", svcErr)
		}
	})

	t.Run("gagal dengan 403 jika akun dinonaktifkan", func(t *testing.T) {
		_, svcErr := svc.LoginInternal(dto.InternalLoginRequest{
			Email:    "andi@bpk.go.id",
			Password: "Rahasia123",
		})
		if svcErr == nil || svcErr.StatusCode != http.StatusForbidden {
			t.Errorf("expected 403 Forbidden for inactive account, got %+v", svcErr)
		}
	})
}

