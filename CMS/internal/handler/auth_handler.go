package handler

import (
	"net/http"

	"CMS/config"
	"CMS/internal/middleware"
	"CMS/internal/model"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct{}

func NewAuthHandler() *AuthHandler {
	return &AuthHandler{}
}

type LoginRequest struct {
	Identity string `json:"identity" binding:"required"` // Email atau NIP
	Password string `json:"password" binding:"required"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

// Login menangani autentikasi pengguna & pustakawan admin
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Format data tidak valid: Identity dan Password wajib diisi",
		})
		return
	}

	var user model.User
	db := config.DB

	// Cari berdasarkan email ATAU NIP/KTP
	err := db.Where("email = ? OR nip_ktp = ?", req.Identity, req.Identity).First(&user).Error
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status":  "error",
			"message": "Kredensial tidak valid: Username/NIP/Email tidak ditemukan",
		})
		return
	}

	// Verifikasi kata sandi bcrypt
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status":  "error",
			"message": "Kredensial tidak valid: Kata sandi salah",
		})
		return
	}

	// Pastikan hanya akun admin atau pustakawan yang dapat masuk ke CMS
	if user.Role != "admin" && user.Role != "librarian" {
		c.JSON(http.StatusForbidden, gin.H{
			"status":  "error",
			"message": "Akses ditolak: hanya akun administrator atau pustakawan yang dapat masuk ke CMS",
		})
		return
	}

	// Buat token JWT
	token, err := middleware.GenerateToken(&user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal menerbitkan token otentikasi: " + err.Error(),
		})
		return
	}

	// Pasang Cookie HTTP-Only untuk Web CMS
	isProd := config.AppConfig.AppEnv == "production"
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("lion_jwt", token, 86400, "/", "", isProd, true)

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Autentikasi berhasil. Selamat datang kembali, " + user.Name,
		"token":   token,
		"user": gin.H{
			"id":          user.ID,
			"name":        user.Name,
			"email":       user.Email,
			"nip_ktp":     user.NipKtp,
			"role":        user.Role,
			"institution": user.Institution,
		},
	})
}

// Me mengembalikan informasi sesi pengguna yang sedang login
func (h *AuthHandler) Me(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "message": "Sesi tidak ditemukan"})
		return
	}

	var user model.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Data pengguna tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"id":          user.ID,
			"name":        user.Name,
			"email":       user.Email,
			"nip_ktp":     user.NipKtp,
			"role":        user.Role,
			"institution": user.Institution,
			"whatsapp":    user.WhatsApp,
		},
	})
}

// ChangePassword memperbarui kata sandi admin
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "message": "Sesi tidak ditemukan"})
		return
	}

	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Validasi gagal: Kata sandi baru minimal 6 karakter",
		})
		return
	}

	var user model.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Pengguna tidak ditemukan"})
		return
	}

	// Verifikasi kata sandi lama
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Kata sandi lama yang Anda masukkan tidak sesuai",
		})
		return
	}

	// Hash kata sandi baru
	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengenkripsi kata sandi baru",
		})
		return
	}

	user.Password = string(newHash)
	if err := config.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal menyimpan kata sandi baru",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Kata sandi kedinasan berhasil diperbarui secara aman",
	})
}

// Logout mengakhiri sesi login dan menghapus cookie
func (h *AuthHandler) Logout(c *gin.Context) {
	isProd := config.AppConfig.AppEnv == "production"
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("lion_jwt", "", -1, "/", "", isProd, true)
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Sesi login berhasil diakhiri",
	})
}

