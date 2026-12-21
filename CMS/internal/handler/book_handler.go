package handler

import (
	"encoding/base64"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"CMS/config"
	"CMS/database/seeder"
	"CMS/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BookHandler struct{}

func NewBookHandler() *BookHandler {
	return &BookHandler{}
}

type BookDTO struct {
	CategoryID     uint   `json:"category_id"`
	CategoryName   string `json:"category_name"`
	CollectionType string `json:"collection_type"`
	Title          string `json:"title" binding:"required"`
	Author         string `json:"author" binding:"required"`
	Publisher      string `json:"publisher"`
	PublishYear    string `json:"publish_year"`
	Edition        string `json:"edition"`
	Language       string `json:"language"`
	PhysicalDesc   string `json:"physical_desc"`
	ISBN           string `json:"isbn"`
	DdcCode        string `json:"ddc_code" binding:"required"`
	BmnCode        string `json:"bmn_code"`
	Synopsis       string `json:"synopsis"`
	StockTotal     int    `json:"stock_total"`
	StockAvailable int    `json:"stock_available"`
	ShelfLocation  string `json:"shelf_location"`
	CoverURL       string `json:"cover_url"`
}

// List mengambil katalog buku fisik dengan filter kategori & pencarian
func (h *BookHandler) List(c *gin.Context) {
	db := config.DB
	query := db.Model(&model.Book{}).Preload("Category")

	catParam := strings.TrimSpace(c.Query("category"))
	if catParam != "" && strings.ToLower(catParam) != "all" && !strings.HasPrefix(strings.ToLower(catParam), "semua") {
		catLower := strings.ToLower(catParam)
		query = query.Joins("JOIN categories ON categories.id = books.category_id").
			Where("LOWER(categories.name) LIKE ? OR LOWER(categories.code) = ?", "%"+catLower+"%", catLower)
	}

	search := strings.TrimSpace(c.Query("search"))
	if search != "" {
		searchTerm := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(books.title) LIKE ? OR LOWER(books.author) LIKE ? OR LOWER(books.ddc_code) LIKE ? OR LOWER(books.bmn_code) LIKE ? OR LOWER(books.publisher) LIKE ?",
			searchTerm, searchTerm, searchTerm, searchTerm, searchTerm,
		)
	}

	var books []model.Book
	err := query.Order("books.id DESC").Find(&books).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengambil katalog buku: " + err.Error(),
		})
		return
	}

	// Agregasi jumlah buku per kategori utama
	var countAll, countKeu, countHkm, countTI, countMnj int64
	db.Model(&model.Book{}).Count(&countAll)
	db.Model(&model.Book{}).Joins("JOIN categories ON categories.id = books.category_id").Where("categories.code = ?", "KEU").Count(&countKeu)
	db.Model(&model.Book{}).Joins("JOIN categories ON categories.id = books.category_id").Where("categories.code = ?", "HKM").Count(&countHkm)
	db.Model(&model.Book{}).Joins("JOIN categories ON categories.id = books.category_id").Where("categories.code = ?", "TI").Count(&countTI)
	db.Model(&model.Book{}).Joins("JOIN categories ON categories.id = books.category_id").Where("categories.code = ?", "MNJ").Count(&countMnj)

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   books,
		"counts": gin.H{
			"all":        countAll,
			"keuangan":   countKeu,
			"hukum":      countHkm,
			"ti":         countTI,
			"manajemen":  countMnj,
		},
	})
}

// ListCategories mengambil master 11 kategori resmi BPK beserta jumlah bukunya
func (h *BookHandler) ListCategories(c *gin.Context) {
	var categories []model.Category
	if err := config.DB.Preload("Books").Find(&categories).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal mengambil kategori"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   categories,
	})
}

// Create menambahkan buku fisik baru
func (h *BookHandler) Create(c *gin.Context) {
	var req BookDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Validasi gagal: Judul, pengarang, dan DDC wajib diisi",
		})
		return
	}

	catID := req.CategoryID
	if catID == 0 && req.CategoryName != "" {
		var cat model.Category
		if err := config.DB.Where("name LIKE ? OR code = ?", "%"+req.CategoryName+"%", req.CategoryName).First(&cat).Error; err == nil {
			catID = cat.ID
		}
	}
	if catID == 0 {
		var defaultCat model.Category
		config.DB.First(&defaultCat)
		catID = defaultCat.ID
	}

	stockTotal := req.StockTotal
	if stockTotal < 1 {
		stockTotal = 1
	}
	stockAvail := req.StockAvailable
	if stockAvail < 0 {
		stockAvail = stockTotal
	}
	if stockAvail > stockTotal {
		stockAvail = stockTotal
	}

	bmn := req.BmnCode
	if bmn == "" {
		bmn = "301.99"
	}

	book := model.Book{
		CategoryID:     catID,
		CollectionType: "buku_tercetak",
		Title:          req.Title,
		Author:         req.Author,
		Publisher:      req.Publisher,
		PublishYear:    req.PublishYear,
		Edition:        req.Edition,
		Language:       req.Language,
		PhysicalDesc:   req.PhysicalDesc,
		ISBN:           req.ISBN,
		DdcCode:        req.DdcCode,
		BmnCode:        bmn,
		Synopsis:       req.Synopsis,
		StockTotal:     stockTotal,
		StockAvailable: stockAvail,
		ShelfLocation:  req.ShelfLocation,
		CoverURL:       req.CoverURL,
	}

	if err := config.DB.Create(&book).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menambahkan buku: " + err.Error()})
		return
	}

	config.DB.Preload("Category").First(&book, book.ID)

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Buku baru berhasil ditambahkan ke katalog fisik",
		"data":    book,
	})
}

// Update mengubah data metadata buku fisik
func (h *BookHandler) Update(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID tidak valid"})
		return
	}

	var book model.Book
	if err := config.DB.First(&book, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Buku tidak ditemukan"})
		return
	}

	var req BookDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format data tidak valid"})
		return
	}

	if req.Title != "" {
		book.Title = req.Title
	}
	if req.Author != "" {
		book.Author = req.Author
	}
	if req.Publisher != "" {
		book.Publisher = req.Publisher
	}
	if req.PublishYear != "" {
		book.PublishYear = req.PublishYear
	}
	if req.Edition != "" {
		book.Edition = req.Edition
	}
	if req.Language != "" {
		book.Language = req.Language
	}
	if req.PhysicalDesc != "" {
		book.PhysicalDesc = req.PhysicalDesc
	}
	if req.ISBN != "" {
		book.ISBN = req.ISBN
	}
	if req.CoverURL != "" {
		book.CoverURL = req.CoverURL
	}
	if req.DdcCode != "" {
		book.DdcCode = req.DdcCode
	}
	if req.BmnCode != "" {
		book.BmnCode = req.BmnCode
	}
	if req.ShelfLocation != "" {
		book.ShelfLocation = req.ShelfLocation
	}
	if req.StockTotal > 0 {
		book.StockTotal = req.StockTotal
	}
	if req.StockAvailable >= 0 {
		book.StockAvailable = req.StockAvailable
	}
	// Validasi agar stok yang tersedia tidak pernah minus dan tidak melebihi total stok
	if book.StockAvailable < 0 {
		book.StockAvailable = 0
	}
	if book.StockAvailable > book.StockTotal {
		book.StockAvailable = book.StockTotal
	}

	// Update Kategori bila diberikan
	if req.CategoryID > 0 {
		book.CategoryID = req.CategoryID
	} else if req.CategoryName != "" {
		var cat model.Category
		if err := config.DB.Where("name LIKE ? OR code = ?", "%"+req.CategoryName+"%", req.CategoryName).First(&cat).Error; err == nil {
			book.CategoryID = cat.ID
		}
	}

	if err := config.DB.Save(&book).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menyimpan perubahan: " + err.Error()})
		return
	}

	config.DB.Preload("Category").First(&book, book.ID)

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Metadata buku fisik berhasil diperbarui",
		"data":    book,
	})
}

// Delete menghapus satu buku dari inventaris
func (h *BookHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID tidak valid"})
		return
	}

	if err := config.DB.Delete(&model.Book{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menghapus buku"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Buku telah dihapus dari inventaris katalog",
	})
}

// UploadCover menangani unggah file cover buku fisik sebagai Base64 Data URL
// agar kompatibel dengan filesystem read-only di serverless (Vercel) maupun lokal.
func (h *BookHandler) UploadCover(c *gin.Context) {
	file, err := c.FormFile("cover")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "File cover tidak ditemukan"})
		return
	}

	const maxCoverSize = 3 << 20 // 3 MB
	if file.Size > maxCoverSize {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Ukuran file cover maksimal 3 MB"})
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	var mimeType string
	switch ext {
	case ".jpg", ".jpeg":
		mimeType = "image/jpeg"
	case ".png":
		mimeType = "image/png"
	case ".webp":
		mimeType = "image/webp"
	default:
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format gambar harus JPG, PNG, atau WEBP"})
		return
	}

	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal membaca file cover"})
		return
	}
	defer src.Close()

	data, err := io.ReadAll(io.LimitReader(src, maxCoverSize+1))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal memproses file cover"})
		return
	}
	if int64(len(data)) > maxCoverSize {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Ukuran file cover maksimal 3 MB"})
		return
	}

	dataURL := "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(data)
	c.JSON(http.StatusOK, gin.H{
		"status":    "success",
		"message":   "Cover berhasil diunggah",
		"cover_url": dataURL,
	})
}

// SyncDefaultCatalog mengganti katalog buku lama dengan 30 buku resmi dari daftar koleksi BPK (stok 3 per buku).
func (h *BookHandler) SyncDefaultCatalog(c *gin.Context) {
	var insertedCount int
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		// Soft-delete buku lama agar riwayat peminjaman tetap aman tanpa melanggar foreign key
		if err := tx.Where("deleted_at IS NULL").Delete(&model.Book{}).Error; err != nil {
			return err
		}
		books := seeder.BuildDefaultBooks(tx)
		for _, b := range books {
			if err := tx.Create(&b).Error; err != nil {
				return err
			}
			insertedCount++
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal memperbarui katalog buku: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Katalog buku berhasil diganti dengan 30 buku resmi (stok 3 per buku).",
		"count":   insertedCount,
	})
}

