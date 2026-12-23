package handler

import (
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"CMS/config"
	"CMS/internal/model"
	"CMS/internal/service"

	"github.com/gin-gonic/gin"
)

type NotificationHandler struct {
	circService *service.CirculationService
}

func NewNotificationHandler() *NotificationHandler {
	return &NotificationHandler{
		circService: service.NewCirculationService(),
	}
}

// ListMyNotifications mengambil daftar kotak masuk notifikasi pengguna aktif
func (h *NotificationHandler) ListMyNotifications(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "message": "Sesi pengguna tidak ditemukan"})
		return
	}
	userID := userIDVal.(uint)
	userEmailVal, _ := c.Get("user_email")
	userEmail, _ := userEmailVal.(string)

	h.circService.SyncUserBookingNotifications(userID, userEmail)

	var notifications []model.Notification
	if err := config.DB.Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(50).
		Find(&notifications).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal memuat kotak masuk notifikasi"})
		return
	}

	var unreadCount int64
	config.DB.Model(&model.Notification{}).
		Where("user_id = ? AND is_read = ?", userID, false).
		Count(&unreadCount)

	c.JSON(http.StatusOK, gin.H{
		"status":       "success",
		"data":         notifications,
		"unread_count": unreadCount,
	})
}

// MarkAsRead menandai satu notifikasi sebagai sudah dibaca
func (h *NotificationHandler) MarkAsRead(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "message": "Sesi pengguna tidak ditemukan"})
		return
	}
	userID := userIDVal.(uint)

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID notifikasi tidak valid"})
		return
	}

	now := time.Now()
	res := config.DB.Model(&model.Notification{}).
		Where("id = ? AND user_id = ?", uint(id), userID).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": &now,
		})
	if res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal memperbarui status notifikasi"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Notifikasi ditandai sudah dibaca"})
}

// MarkAllAsRead menandai seluruh notifikasi pengguna sebagai sudah dibaca
func (h *NotificationHandler) MarkAllAsRead(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "message": "Sesi pengguna tidak ditemukan"})
		return
	}
	userID := userIDVal.(uint)

	now := time.Now()
	if err := config.DB.Model(&model.Notification{}).
		Where("user_id = ? AND is_read = ?", userID, false).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": &now,
		}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menandai seluruh notifikasi"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Seluruh notifikasi ditandai sudah dibaca"})
}

// RunAutoReminders menjalankan pengecekan otomatis H-3, H-1, dan terlambat (untuk Vercel Cron / Admin)
func (h *NotificationHandler) RunAutoReminders(c *gin.Context) {
	cronSecret := strings.TrimSpace(os.Getenv("CRON_SECRET"))
	if config.AppConfig.AppEnv == "production" && cronSecret == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "message": "CRON_SECRET belum dikonfigurasi"})
		return
	}
	if cronSecret != "" {
		authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
		querySecret := strings.TrimSpace(c.Query("secret"))
		if authHeader != "Bearer "+cronSecret && querySecret != cronSecret {
			c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "message": "Unauthorized cron trigger"})
			return
		}
	}

	result, err := h.circService.ProcessAutoReminders()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   result,
	})
}

