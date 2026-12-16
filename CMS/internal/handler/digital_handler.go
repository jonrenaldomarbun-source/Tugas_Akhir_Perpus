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

// resolveDigitalCategoryID mencari ID kategori berdasarkan nama atau kode kategori.
func resolveDigitalCategoryID(categoryName string, fallback uint) uint {
	if categoryName == "" {
		return fallback
	}
	var cat model.Category
	if err := config.DB.Where("name LIKE ? OR code = ?", "%"+categoryName+"%", categoryName).First(&cat).Error; err == nil {
		return cat.ID
	}
	return fallback
}

// saveUploadedPDF menyimpan berkas PDF yang diunggah dan mengembalikan path publik serta ukuran file.
func saveUploadedPDF(c *gin.Context) (savedPath string, fileSize string, hasFile bool, statusCode int, errMsg string) {
	file, err := c.FormFile("pdf_file")
	if err != nil || file == nil {
		return "", "", false, 0, ""
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".pdf" {
		return "", "", true, http.StatusBadRequest, "Hanya berkas format .pdf yang diizinkan untuk dokumen digital"
	}

	uploadDir := "./web/static/uploads/documents"
	_ = os.MkdirAll(uploadDir, 0755)

	filename := fmt.Sprintf("doc_%d_%s", time.Now().UnixNano(), filepath.Base(file.Filename))
	dst := filepath.Join(uploadDir, filename)
	if err := c.SaveUploadedFile(file, dst); err != nil {
		return "", "", true, http.StatusInternalServerError, "Gagal menyimpan berkas PDF: " + err.Error()
	}

	fileSizeMB := float64(file.Size) / (1024 * 1024)
	return "/assets/uploads/documents/" + filename, fmt.Sprintf("%.1f MB", fileSizeMB), true, 0, ""
}

// removeLocalDocumentFile menghapus berkas PDF lokal lama jika berada di folder uploads/documents.
func removeLocalDocumentFile(filePath string) {
	if strings.HasPrefix(filePath, "/assets/uploads/documents/") {
		localPath := "." + strings.Replace(filePath, "/assets", "/web/static", 1)
		_ = os.Remove(localPath)
	}
}

// isLocalDocumentAvailable memeriksa apakah berkas PDF fisik benar-benar ada di disk server.
func isLocalDocumentAvailable(filePath string) bool {
	var localPath string
	switch {
	case strings.HasPrefix(filePath, "/assets/"):
		localPath = "." + strings.Replace(filePath, "/assets", "/web/static", 1)
	case strings.HasPrefix(filePath, "/static/"):
		localPath = "." + strings.Replace(filePath, "/static", "/web/static", 1)
	default:
		return false
	}

	info, err := os.Stat(localPath)
	return err == nil && !info.IsDir()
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

	catID := resolveDigitalCategoryID(categoryName, 1)

	savedFilePath, fileSizeStr, hasFile, statusCode, errMsg := saveUploadedPDF(c)
	if errMsg != "" {
		c.JSON(statusCode, gin.H{"status": "error", "message": errMsg})
		return
	}
	if !hasFile {
		// Mock path jika diinput tanpa berkas fisik
		savedFilePath = fmt.Sprintf("/assets/uploads/documents/%s.pdf", strings.ReplaceAll(regNumber, "/", "_"))
		fileSizeStr = "8.5 MB"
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

// Update memperbarui metadata dokumen digital dan/atau mengganti berkas PDF
func (h *DigitalHandler) Update(c *gin.Context) {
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

	title := strings.TrimSpace(c.PostForm("title"))
	if title == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Judul dokumen digital wajib diisi",
		})
		return
	}

	col.Title = title
	if regNumber := strings.TrimSpace(c.PostForm("reg_number")); regNumber != "" {
		col.RegNumber = regNumber
	}
	if author := strings.TrimSpace(c.PostForm("author")); author != "" {
		col.Author = author
	}
	if c.PostForm("synopsis") != "" || strings.TrimSpace(c.PostForm("synopsis")) == "" {
		col.Synopsis = strings.TrimSpace(c.PostForm("synopsis"))
	}
	if categoryName := strings.TrimSpace(c.PostForm("category_name")); categoryName != "" {
		col.CategoryID = resolveDigitalCategoryID(categoryName, col.CategoryID)
	}
	if collectionType := strings.TrimSpace(c.PostForm("collection_type")); collectionType != "" {
		col.CollectionType = collectionType
	}
	if pageCountStr := strings.TrimSpace(c.PostForm("page_count")); pageCountStr != "" {
		if pageCount, convErr := strconv.Atoi(pageCountStr); convErr == nil && pageCount > 0 {
			col.PageCount = pageCount
		}
	}

	savedFilePath, fileSizeStr, hasFile, statusCode, errMsg := saveUploadedPDF(c)
	if errMsg != "" {
		c.JSON(statusCode, gin.H{"status": "error", "message": errMsg})
		return
	}
	if hasFile {
		removeLocalDocumentFile(col.FilePath)
		col.FilePath = savedFilePath
		col.FileSize = fileSizeStr
	}

	col.UpdatedAt = time.Now()

	if err := config.DB.Save(&col).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal memperbarui koleksi digital: " + err.Error(),
		})
		return
	}

	_ = config.DB.Preload("Category").First(&col, col.ID)

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Dokumen digital '" + col.Title + "' berhasil diperbarui.",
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
	removeLocalDocumentFile(col.FilePath)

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
	fileAvailable := isLocalDocumentAvailable(col.FilePath)

	c.JSON(http.StatusOK, gin.H{
		"status":         "success",
		"data":           col,
		"file_available": fileAvailable,
		"security": gin.H{
			"watermark_text": watermarkInfo,
			"drm_protected":  true,
		},
	})
}
