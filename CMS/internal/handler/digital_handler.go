package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"CMS/config"
	"CMS/internal/model"

	"github.com/gin-gonic/gin"
)

type DigitalHandler struct{}

func NewDigitalHandler() *DigitalHandler {
	return &DigitalHandler{}
}

// List mengambil daftar koleksi naskah digital / PDF
func (h *DigitalHandler) List(c *gin.Context) {
	var collections []model.DigitalCollection
	err := config.DB.Preload("Category").Order("id ASC").Find(&collections).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengambil koleksi PDF: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   collections,
	})
}

// View mengembalikan data pembacaan PDF dengan proteksi watermarking
func (h *DigitalHandler) View(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID tidak valid"})
		return
	}

	var col model.DigitalCollection
	if err := config.DB.Preload("Category").First(&col, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Dokumen PDF tidak ditemukan"})
		return
	}

	// Tambah hit download/view count
	col.DownloadCount += 1
	_ = config.DB.Save(&col)

	userNip := c.GetString("user_nip")
	if userNip == "" {
		userNip = "19880412 201101 1 003"
	}
	userName := c.GetString("user_name")
	if userName == "" {
		userName = "Pustakawan Admin"
	}

	watermarkInfo := fmt.Sprintf("DILINDUNGI HAK CIPTA BPK RI • DIAKSES OLEH: %s (%s)", userName, userNip)

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   col,
		"security": gin.H{
			"watermark_text": watermarkInfo,
			"drm_protected":  true,
		},
	})
}

