package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"CMS/config"
	"CMS/internal/model"
	"CMS/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

type AttendanceHandler struct{}

func NewAttendanceHandler() *AttendanceHandler {
	return &AttendanceHandler{}
}

type CreateAttendanceRequest struct {
	VisitorName        string `json:"visitor_name" binding:"required"`
	VisitorType        string `json:"visitor_type" binding:"required"` // 'internal', 'external'
	NipNik             string `json:"nip_nik"`
	Institution        string `json:"institution"`
	VerificationMethod string `json:"verification_method"` // 'face_recognition', 'manual', 'qr_code'
	GateLocation       string `json:"gate_location"`
}

// List mengambil riwayat presensi kehadiran dengan filter pencarian dan tipe
func (h *AttendanceHandler) List(c *gin.Context) {
	db := config.DB
	query := db.Model(&model.Attendance{})

	search := c.Query("search")
	if search != "" {
		searchTerm := "%" + search + "%"
		query = query.Where("visitor_name LIKE ? OR institution LIKE ? OR nip_nik LIKE ?", searchTerm, searchTerm, searchTerm)
	}

	userType := c.Query("user_type")
	if userType != "" && userType != "all" {
		query = query.Where("visitor_type = ?", userType)
	}

	var total int64
	query.Count(&total)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 50
	}
	offset := (page - 1) * limit

	var attendances []model.Attendance
	err := query.Order("checkin_time DESC").Limit(limit).Offset(offset).Find(&attendances).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengambil data riwayat presensi: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   attendances,
		"meta": gin.H{
			"total": total,
			"page":  page,
			"limit": limit,
		},
	})
}

// Create menyimpan data presensi manual fallback atau check-in harian dari aplikasi
func (h *AttendanceHandler) Create(c *gin.Context) {
	var req CreateAttendanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Validasi gagal: Nama pemustaka dan tipe pengunjung wajib diisi",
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

	now := time.Now()
	// Jika berasal dari user yang login, batasi presensi mandiri maksimal 1x per hari
	if userIDPtr != nil {
		dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		dayEnd := dayStart.Add(24 * time.Hour)
		var existing model.Attendance
		if err := config.DB.Where("user_id = ? AND checkin_time >= ? AND checkin_time < ?", *userIDPtr, dayStart, dayEnd).
			Order("checkin_time DESC").First(&existing).Error; err == nil {
			c.JSON(http.StatusOK, gin.H{
				"status":             "success",
				"already_checked_in": true,
				"message":            "Anda sudah mengisi daftar hadir hari ini",
				"data":               existing,
			})
			return
		}
	}

	method := req.VerificationMethod
	if method == "" {
		method = "manual"
	}

	gate := req.GateLocation
	if gate == "" {
		gate = "Resepsionis TU"
	}

	att := model.Attendance{
		UserID:             userIDPtr,
		VisitorName:        req.VisitorName,
		VisitorType:        req.VisitorType,
		NipNik:             req.NipNik,
		Institution:        req.Institution,
		VerificationMethod: method,
		GateLocation:       gate,
		CheckinTime:        now,
		CreatedAt:          now,
	}

	if err := config.DB.Create(&att).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mencatat presensi: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":             "success",
		"already_checked_in": false,
		"message":            "Presensi pemustaka berhasil dicatat",
		"data":               att,
	})
}

// MyTodayStatus memeriksa apakah pengguna yang sedang login sudah mengisi daftar hadir hari ini
func (h *AttendanceHandler) MyTodayStatus(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "message": "Sesi pengguna tidak ditemukan"})
		return
	}
	userID := userIDVal.(uint)

	now := time.Now()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	dayEnd := dayStart.Add(24 * time.Hour)

	var existing model.Attendance
	err := config.DB.Where("user_id = ? AND checkin_time >= ? AND checkin_time < ?", userID, dayStart, dayEnd).
		Order("checkin_time DESC").First(&existing).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"status":           "success",
			"checked_in_today": false,
			"data":             nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":           "success",
		"checked_in_today": true,
		"data":             existing,
	})
}

// Export menghasilkan berkas Excel (.xlsx) resmi dengan kop BPK RI
func (h *AttendanceHandler) Export(c *gin.Context) {
	var attendances []model.Attendance
	err := config.DB.Order("checkin_time DESC").Find(&attendances).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal membaca data untuk ekspor"})
		return
	}

	f := excelize.NewFile()
	defer f.Close()

	sheetName := "Daftar Hadir"
	f.SetSheetName("Sheet1", sheetName)

	// Styling Judul Header
	titleStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 13, Color: "800000"},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})
	subTitleStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: false, Size: 10, Color: "333333"},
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
	rowStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 9},
		Alignment: &excelize.Alignment{Vertical: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "E5E5E5", Style: 1},
			{Type: "top", Color: "E5E5E5", Style: 1},
			{Type: "bottom", Color: "E5E5E5", Style: 1},
			{Type: "right", Color: "E5E5E5", Style: 1},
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

	// Judul Kop Dokumen
	_ = f.MergeCell(sheetName, "A1", "G1")
	_ = f.SetCellValue(sheetName, "A1", "BADAN PEMERIKSA KEUANGAN REPUBLIK INDONESIA")
	_ = f.SetCellStyle(sheetName, "A1", "G1", titleStyle)

	_ = f.MergeCell(sheetName, "A2", "G2")
	_ = f.SetCellValue(sheetName, "A2", "PERWAKILAN PROVINSI LAMPUNG • PERPUSTAKAAN DIGITAL (PORTAL LION)")
	_ = f.SetCellStyle(sheetName, "A2", "G2", subTitleStyle)

	_ = f.MergeCell(sheetName, "A3", "G3")
	_ = f.SetCellValue(sheetName, "A3", fmt.Sprintf("Rekapitulasi Daftar Hadir Kunjungan Pemustaka — Diekspor pada: %s", time.Now().Format("02 Jan 2006, 15:04 WIB")))
	_ = f.SetCellStyle(sheetName, "A3", "G3", subTitleStyle)

	// Header Tabel (Baris 5)
	headers := []string{"NO", "NAMA PEMUSTAKA", "INSTANSI / UNIT KERJA", "TIPE", "ID / NIP / NIDN", "METODE VERIFIKASI", "WAKTU CHECK-IN & LOKASI"}
	cols := []string{"A", "B", "C", "D", "E", "F", "G"}
	for i, h := range headers {
		cell := fmt.Sprintf("%s5", cols[i])
		_ = f.SetCellValue(sheetName, cell, h)
		_ = f.SetCellStyle(sheetName, cell, cell, headerTableStyle)
	}

	// Baris Data
	startRow := 6
	for idx, att := range attendances {
		rowNum := startRow + idx

		tipeLabel := "Eksternal"
		if att.VisitorType == "internal" {
			tipeLabel = "Internal BPK"
		}

		metodeLabel := att.VerificationMethod
		if att.VerificationMethod == "face_recognition" {
			metodeLabel = "Face Recognition (Biometrik)"
		} else if att.VerificationMethod == "qr_code" {
			metodeLabel = "QR Code Kios"
		} else if att.VerificationMethod == "manual" {
			metodeLabel = "Presensi Manual"
		}

		waktuStr := fmt.Sprintf("%s (%s)", att.CheckinTime.Format("02/01/2006 15:04 WIB"), att.GateLocation)

		_ = f.SetCellValue(sheetName, fmt.Sprintf("A%d", rowNum), idx+1)
		_ = f.SetCellValue(sheetName, fmt.Sprintf("B%d", rowNum), att.VisitorName)
		_ = f.SetCellValue(sheetName, fmt.Sprintf("C%d", rowNum), att.Institution)
		_ = f.SetCellValue(sheetName, fmt.Sprintf("D%d", rowNum), tipeLabel)
		_ = f.SetCellValue(sheetName, fmt.Sprintf("E%d", rowNum), att.NipNik)
		_ = f.SetCellValue(sheetName, fmt.Sprintf("F%d", rowNum), metodeLabel)
		_ = f.SetCellValue(sheetName, fmt.Sprintf("G%d", rowNum), waktuStr)

		_ = f.SetCellStyle(sheetName, fmt.Sprintf("A%d", rowNum), fmt.Sprintf("A%d", rowNum), centerStyle)
		_ = f.SetCellStyle(sheetName, fmt.Sprintf("B%d", rowNum), fmt.Sprintf("B%d", rowNum), rowStyle)
		_ = f.SetCellStyle(sheetName, fmt.Sprintf("C%d", rowNum), fmt.Sprintf("C%d", rowNum), rowStyle)
		_ = f.SetCellStyle(sheetName, fmt.Sprintf("D%d", rowNum), fmt.Sprintf("D%d", rowNum), centerStyle)
		_ = f.SetCellStyle(sheetName, fmt.Sprintf("E%d", rowNum), fmt.Sprintf("E%d", rowNum), centerStyle)
		_ = f.SetCellStyle(sheetName, fmt.Sprintf("F%d", rowNum), fmt.Sprintf("F%d", rowNum), centerStyle)
		_ = f.SetCellStyle(sheetName, fmt.Sprintf("G%d", rowNum), fmt.Sprintf("G%d", rowNum), rowStyle)
	}

	// Auto-width kolom
	_ = f.SetColWidth(sheetName, "A", "A", 6)
	_ = f.SetColWidth(sheetName, "B", "B", 30)
	_ = f.SetColWidth(sheetName, "C", "C", 35)
	_ = f.SetColWidth(sheetName, "D", "D", 16)
	_ = f.SetColWidth(sheetName, "E", "E", 24)
	_ = f.SetColWidth(sheetName, "F", "F", 28)
	_ = f.SetColWidth(sheetName, "G", "G", 32)

	filename := fmt.Sprintf("Laporan_Daftar_Hadir_%s.xlsx", time.Now().Format("20060102_150405"))
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Header("Content-Transfer-Encoding", "binary")

	_ = f.Write(c.Writer)
}

// Delete menghapus satu catatan presensi kehadiran dari database
func (h *AttendanceHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID tidak valid"})
		return
	}

	var att model.Attendance
	if err := config.DB.First(&att, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Data presensi tidak ditemukan"})
		return
	}

	if err := config.DB.Delete(&att).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menghapus presensi"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Catatan presensi kehadiran berhasil dihapus",
	})
}


