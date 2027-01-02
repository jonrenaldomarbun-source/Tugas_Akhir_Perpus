package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"CMS/config"
	"CMS/internal/model"
	"CMS/internal/service"
	"CMS/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

type BookingHandler struct {
	circService *service.CirculationService
}

func NewBookingHandler() *BookingHandler {
	return &BookingHandler{
		circService: service.NewCirculationService(),
	}
}

type CreateBookingRequest struct {
	BorrowerName  string `json:"borrower_name" binding:"required"`
	BorrowerPhone string `json:"borrower_phone" binding:"required"`
	BorrowerEmail string `json:"borrower_email" binding:"required"`
	BookCode      string `json:"book_code"`
	BookTitle     string `json:"book_title"`
	BookID        uint   `json:"book_id"`
}

// List mengambil daftar sirkulasi peminjaman dengan filter status & pencarian
func (h *BookingHandler) List(c *gin.Context) {
	db := config.DB

	// Hitung statistik counter filter tab
	var countAll, countBorrowed, countReturned, countOverdue int64
	db.Model(&model.Booking{}).Count(&countAll)
	db.Model(&model.Booking{}).Where("status = ?", "borrowed").Count(&countBorrowed)
	db.Model(&model.Booking{}).Where("status = ?", "returned").Count(&countReturned)
	db.Model(&model.Booking{}).Where("status = ?", "overdue").Count(&countOverdue)

	query := db.Model(&model.Booking{}).Preload("Book")

	status := c.Query("status")
	if status != "" && status != "all" {
		query = query.Where("status = ?", status)
	}

	search := c.Query("search")
	if search != "" {
		searchTerm := "%" + strings.ToLower(search) + "%"
		query = query.Joins("LEFT JOIN books ON books.id = bookings.book_id").
			Where("LOWER(bookings.borrower_name) LIKE ? OR LOWER(bookings.borrower_email) LIKE ? OR LOWER(books.title) LIKE ? OR LOWER(books.bmn_code) LIKE ?",
				searchTerm, searchTerm, searchTerm, searchTerm)
	}

	var bookings []model.Booking
	err := query.Order("bookings.created_at DESC").Find(&bookings).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengambil data peminjaman: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   bookings,
		"counts": gin.H{
			"all":        countAll,
			"borrowed":   countBorrowed,
			"returned":   countReturned,
			"overdue":    countOverdue,
		},
	})
}

// MyBookings mengambil daftar booking milik pemustaka yang sedang login
func (h *BookingHandler) MyBookings(c *gin.Context) {
	db := config.DB
	userIDVal, _ := c.Get("user_id")
	userEmailVal, _ := c.Get("user_email")

	userID, _ := userIDVal.(uint)
	userEmail, _ := userEmailVal.(string)

	query := db.Model(&model.Booking{}).Preload("Book")
	if userID > 0 && userEmail != "" {
		query = query.Where("user_id = ? OR LOWER(borrower_email) = LOWER(?)", userID, userEmail)
	} else if userID > 0 {
		query = query.Where("user_id = ?", userID)
	} else if userEmail != "" {
		query = query.Where("LOWER(borrower_email) = LOWER(?)", userEmail)
	} else {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status":  "error",
			"message": "Identitas pengguna tidak ditemukan",
		})
		return
	}

	status := c.Query("status")
	if status != "" && status != "all" {
		query = query.Where("LOWER(status) = LOWER(?)", status)
	}

	var bookings []model.Booking
	if err := query.Order("created_at DESC").Find(&bookings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengambil daftar booking Anda: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   bookings,
	})
}

// Create mencatat peminjaman baru dengan validasi stok atomik & aturan 21 hari
func (h *BookingHandler) Create(c *gin.Context) {
	var req CreateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Validasi gagal: Nama peminjam, telepon, dan email wajib diisi",
		})
		return
	}

	var userIDPtr *uint
	if authHeader := c.GetHeader("Authorization"); strings.HasPrefix(authHeader, "Bearer ") {
		tokenString := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		if claims, err := utils.ParseAccessToken(tokenString); err == nil {
			uid := claims.UserID
			userIDPtr = &uid
		}
	}

	booking, err := h.circService.CreateBooking(service.CreateBookingDTO{
		UserID:        userIDPtr,
		BorrowerName:  req.BorrowerName,
		BorrowerPhone: req.BorrowerPhone,
		BorrowerEmail: req.BorrowerEmail,
		BookCode:      req.BookCode,
		BookTitle:     req.BookTitle,
		BookID:        req.BookID,
	})

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Peminjaman buku berhasil dicatat selama 21 hari kalender.",
		"data":    booking,
	})
}

// CancelMyBooking membatalkan booking milik pengguna yang sedang login & mengembalikan stok buku
func (h *BookingHandler) CancelMyBooking(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "message": "Sesi pengguna tidak ditemukan"})
		return
	}
	userID := userIDVal.(uint)
	userEmailVal, _ := c.Get("user_email")
	userEmail, _ := userEmailVal.(string)

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID booking tidak valid"})
		return
	}

	var booking model.Booking
	if err := config.DB.First(&booking, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Data booking tidak ditemukan"})
		return
	}

	isOwner := (booking.UserID != nil && *booking.UserID == userID) ||
		(userEmail != "" && strings.EqualFold(strings.TrimSpace(booking.BorrowerEmail), strings.TrimSpace(userEmail)))
	if !isOwner {
		c.JSON(http.StatusForbidden, gin.H{"status": "error", "message": "Anda tidak memiliki izin membatalkan booking ini"})
		return
	}

	if booking.Status != "borrowed" && booking.Status != "pending" && booking.Status != "approved" {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Booking dengan status saat ini tidak dapat dibatalkan"})
		return
	}

	err = config.DB.Transaction(func(tx *gorm.DB) error {
		var book model.Book
		if err := tx.First(&book, booking.BookID).Error; err == nil {
			book.StockAvailable += 1
			if book.StockAvailable > book.StockTotal {
				book.StockAvailable = book.StockTotal
			}
			if err := tx.Save(&book).Error; err != nil {
				return err
			}
		}

		booking.Status = "cancelled"
		booking.Notes = "Dibatalkan oleh pemohon"
		booking.UpdatedAt = time.Now()
		return tx.Save(&booking).Error
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal membatalkan booking: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Booking buku berhasil dibatalkan dan stok buku telah dikembalikan.",
		"data":    booking,
	})
}

// ToggleReturn mengeksekusi pengembalian buku 1-klik (borrowed/overdue <-> returned)
func (h *BookingHandler) ToggleReturn(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID peminjaman tidak valid"})
		return
	}

	booking, err := h.circService.ToggleReturnStatus(uint(id))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": err.Error()})
		return
	}

	actionMsg := "Buku berhasil ditandai Sudah Dikembalikan."
	if booking.Status != "returned" {
		actionMsg = "Status buku dikembalikan menjadi Sedang Dipinjam."
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": actionMsg,
		"data":    booking,
	})
}

// SendReminder memproses teguran pengembalian via WhatsApp & Email
func (h *BookingHandler) SendReminder(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID peminjaman tidak valid"})
		return
	}

	result, err := h.circService.SendReminder(uint(id))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   result,
	})
}

// GetReceipt mencetak atau mengunduh Form / Surat Tanda Terima Peminjaman
func (h *BookingHandler) GetReceipt(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID peminjaman tidak valid"})
		return
	}

	var booking model.Booking
	if err := config.DB.Preload("Book").First(&booking, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Data peminjaman tidak ditemukan"})
		return
	}

	format := c.DefaultQuery("format", "html")
	if format == "json" {
		c.JSON(http.StatusOK, gin.H{"status": "success", "data": booking})
		return
	}

	receiptHTML := h.circService.GenerateReceiptHTML(&booking)
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(receiptHTML))
}

// Delete menghapus satu transaksi peminjaman
func (h *BookingHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID tidak valid"})
		return
	}

	if err := config.DB.Delete(&model.Booking{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menghapus data"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Data peminjaman berhasil dihapus",
	})
}

// DeleteAll menghapus seluruh data transaksi peminjaman
func (h *BookingHandler) DeleteAll(c *gin.Context) {
	if err := config.DB.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&model.Booking{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal membersihkan riwayat peminjaman"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Seluruh riwayat booking buku berhasil dibersihkan",
	})
}

// Export mengunduh rekapitulasi sirkulasi peminjaman ke format Excel (.xlsx)
func (h *BookingHandler) Export(c *gin.Context) {
	var bookings []model.Booking
	err := config.DB.Preload("Book").Order("created_at DESC").Find(&bookings).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal membaca data sirkulasi"})
		return
	}

	f := excelize.NewFile()
	defer f.Close()

	sheetName := "Sirkulasi Buku"
	f.SetSheetName("Sheet1", sheetName)

	titleStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 13, Color: "800000"},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})
	subTitleStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 10, Color: "444444"},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})
	headerTableStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF", Size: 10},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"800000"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "CCCCCC", Style: 1},
			{Type: "top", Color: "CCCCCC", Style: 1},
			{Type: "bottom", Color: "CCCCCC", Style: 1},
			{Type: "right", Color: "CCCCCC", Style: 1},
		},
	})
	centerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 9},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "E5E5E5", Style: 1},
			{Type: "top", Color: "E5E5E5", Style: 1},
			{Type: "bottom", Color: "E5E5E5", Style: 1},
			{Type: "right", Color: "E5E5E5", Style: 1},
		},
	})
	leftStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 9},
		Alignment: &excelize.Alignment{Vertical: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "E5E5E5", Style: 1},
			{Type: "top", Color: "E5E5E5", Style: 1},
			{Type: "bottom", Color: "E5E5E5", Style: 1},
			{Type: "right", Color: "E5E5E5", Style: 1},
		},
	})

	_ = f.MergeCell(sheetName, "A1", "H1")
	_ = f.SetCellValue(sheetName, "A1", "BADAN PEMERIKSA KEUANGAN REPUBLIK INDONESIA")
	_ = f.SetCellStyle(sheetName, "A1", "H1", titleStyle)

	_ = f.MergeCell(sheetName, "A2", "H2")
	_ = f.SetCellValue(sheetName, "A2", "PERWAKILAN PROVINSI LAMPUNG • LAPORAN SIRKULASI & PEMINJAMAN BUKU FISIK (21 HARI)")
	_ = f.SetCellStyle(sheetName, "A2", "H2", subTitleStyle)

	headers := []string{"NO", "NO. RESI", "NAMA PEMINJAM", "KONTAK / EMAIL", "KODE BUKU", "JUDUL BUKU", "MASA PINJAM (21 HARI)", "STATUS SIRKULASI"}
	cols := []string{"A", "B", "C", "D", "E", "F", "G", "H"}
	for i, h := range headers {
		cell := fmt.Sprintf("%s4", cols[i])
		_ = f.SetCellValue(sheetName, cell, h)
		_ = f.SetCellStyle(sheetName, cell, cell, headerTableStyle)
	}

	startRow := 5
	for idx, b := range bookings {
		rowNum := startRow + idx

		statusLabel := "Sedang Dipinjam"
		if b.Status == "returned" {
			statusLabel = "Sudah Dikembalikan"
		} else if b.Status == "overdue" {
			statusLabel = "Lewat 21 Hari (Terlambat)"
		}

		kontak := fmt.Sprintf("%s / %s", b.BorrowerPhone, b.BorrowerEmail)
		masaPinjam := fmt.Sprintf("%s s/d %s", b.BorrowDate.Format("02/01/2006"), b.DueDate.Format("02/01/2006"))

		_ = f.SetCellValue(sheetName, fmt.Sprintf("A%d", rowNum), idx+1)
		_ = f.SetCellValue(sheetName, fmt.Sprintf("B%d", rowNum), b.ReceiptNumber)
		_ = f.SetCellValue(sheetName, fmt.Sprintf("C%d", rowNum), b.BorrowerName)
		_ = f.SetCellValue(sheetName, fmt.Sprintf("D%d", rowNum), kontak)
		_ = f.SetCellValue(sheetName, fmt.Sprintf("E%d", rowNum), b.Book.BmnCode)
		_ = f.SetCellValue(sheetName, fmt.Sprintf("F%d", rowNum), b.Book.Title)
		_ = f.SetCellValue(sheetName, fmt.Sprintf("G%d", rowNum), masaPinjam)
		_ = f.SetCellValue(sheetName, fmt.Sprintf("H%d", rowNum), statusLabel)

		_ = f.SetCellStyle(sheetName, fmt.Sprintf("A%d", rowNum), fmt.Sprintf("A%d", rowNum), centerStyle)
		_ = f.SetCellStyle(sheetName, fmt.Sprintf("B%d", rowNum), fmt.Sprintf("B%d", rowNum), centerStyle)
		_ = f.SetCellStyle(sheetName, fmt.Sprintf("C%d", rowNum), fmt.Sprintf("C%d", rowNum), leftStyle)
		_ = f.SetCellStyle(sheetName, fmt.Sprintf("D%d", rowNum), fmt.Sprintf("D%d", rowNum), leftStyle)
		_ = f.SetCellStyle(sheetName, fmt.Sprintf("E%d", rowNum), fmt.Sprintf("E%d", rowNum), centerStyle)
		_ = f.SetCellStyle(sheetName, fmt.Sprintf("F%d", rowNum), fmt.Sprintf("F%d", rowNum), leftStyle)
		_ = f.SetCellStyle(sheetName, fmt.Sprintf("G%d", rowNum), fmt.Sprintf("G%d", rowNum), centerStyle)
		_ = f.SetCellStyle(sheetName, fmt.Sprintf("H%d", rowNum), fmt.Sprintf("H%d", rowNum), centerStyle)
	}

	_ = f.SetColWidth(sheetName, "A", "A", 6)
	_ = f.SetColWidth(sheetName, "B", "B", 22)
	_ = f.SetColWidth(sheetName, "C", "C", 24)
	_ = f.SetColWidth(sheetName, "D", "D", 36)
	_ = f.SetColWidth(sheetName, "E", "E", 14)
	_ = f.SetColWidth(sheetName, "F", "F", 38)
	_ = f.SetColWidth(sheetName, "G", "G", 26)
	_ = f.SetColWidth(sheetName, "H", "H", 24)

	filename := fmt.Sprintf("Laporan_Sirkulasi_Buku_%s.xlsx", time.Now().Format("20060102_150405"))
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Header("Content-Transfer-Encoding", "binary")

	_ = f.Write(c.Writer)
}
