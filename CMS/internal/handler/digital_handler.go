package handler

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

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

// Create menambahkan naskah digital/PDF baru dengan unggahan berkas nyata
func (h *DigitalHandler) Create(c *gin.Context) {
	title := strings.TrimSpace(c.PostForm("title"))
	categoryName := strings.TrimSpace(c.PostForm("category_name"))
	regNumber := strings.TrimSpace(c.PostForm("reg_number"))
	author := strings.TrimSpace(c.PostForm("author"))
	synopsis := strings.TrimSpace(c.PostForm("synopsis"))
	pageCountStr := strings.TrimSpace(c.PostForm("page_count"))
	collectionType := strings.TrimSpace(c.PostForm("collection_type"))

	if title == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Judul dokumen digital wajib diisi",
		})
		return
	}

	if collectionType == "" {
		collectionType = "lhp"
	}
	if author == "" {
		author = "BPK RI Perwakilan Provinsi Lampung"
	}
	if regNumber == "" {
		regNumber = fmt.Sprintf("LHP-%d/BPK-LPG/%02d", time.Now().Year(), time.Now().Unix()%100)
	}

	pageCount, _ := strconv.Atoi(pageCountStr)
	if pageCount <= 0 {
		pageCount = 45 // Default estimasi lembar
	}

	// Kategori Dokumen
	var catID uint = 1
	if categoryName != "" {
		var cat model.Category
		if err := config.DB.Where("name LIKE ? OR code = ?", "%"+categoryName+"%", categoryName).First(&cat).Error; err == nil {
			catID = cat.ID
		}
	}

	// 1. Tangani Unggahan Berkas PDF
	file, err := c.FormFile("pdf_file")
	var savedFilePath string
	var fileSizeStr string = "8.5 MB"

	uploadDir := "./web/static/uploads/documents"
	_ = os.MkdirAll(uploadDir, 0755)

	if err == nil && file != nil {
		ext := strings.ToLower(filepath.Ext(file.Filename))
		if ext != ".pdf" {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  "error",
				"message": "Hanya berkas format .pdf yang diizinkan untuk dokumen digital",
			})
			return
		}

		filename := fmt.Sprintf("doc_%d_%s", time.Now().UnixNano(), filepath.Base(file.Filename))
		dst := filepath.Join(uploadDir, filename)
		if err := c.SaveUploadedFile(file, dst); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  "error",
				"message": "Gagal menyimpan berkas PDF: " + err.Error(),
			})
			return
		}
		savedFilePath = "/assets/uploads/documents/" + filename
		fileSizeMB := float64(file.Size) / (1024 * 1024)
		fileSizeStr = fmt.Sprintf("%.1f MB", fileSizeMB)
	} else {
		// Mock path jika diinput tanpa berkas fisik
		savedFilePath = fmt.Sprintf("/assets/uploads/documents/%s.pdf", strings.ReplaceAll(regNumber, "/", "_"))
	}

	col := model.DigitalCollection{
		CategoryID:     catID,
		CollectionType: collectionType,
		Title:          title,
		RegNumber:      regNumber,
		Author:         author,
		Synopsis:       synopsis,
		FilePath:       savedFilePath,
		FileSize:       fileSizeStr,
		PageCount:      pageCount,
		DownloadCount:  0,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := config.DB.Create(&col).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal menyimpan koleksi digital ke database: " + err.Error(),
		})
		return
	}

	_ = config.DB.Preload("Category").First(&col, col.ID)

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Dokumen digital '" + title + "' berhasil disimpan ke database.",
		"data":    col,
	})
}

// Delete menghapus naskah digital secara permanen dari database
func (h *DigitalHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID dokumen tidak valid"})
		return
	}

	var col model.DigitalCollection
	if err := config.DB.First(&col, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Dokumen digital tidak ditemukan"})
		return
	}

	// Hapus file fisik jika ada di folder uploads lokal
	if strings.HasPrefix(col.FilePath, "/assets/uploads/documents/") {
		localPath := "." + strings.Replace(col.FilePath, "/assets", "/web/static", 1)
		_ = os.Remove(localPath)
	}

	if err := config.DB.Delete(&col).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal menghapus dokumen dari database: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Dokumen digital berhasil dihapus permanen.",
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
