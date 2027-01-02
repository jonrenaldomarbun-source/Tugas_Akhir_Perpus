package handler

import (
	"encoding/base64"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"CMS/config"
	"CMS/internal/model"
	"CMS/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

type VisitHandler struct{}

func NewVisitHandler() *VisitHandler {
	return &VisitHandler{}
}

type CreateVisitRequest struct {
	InstitutionName string `json:"institution_name" binding:"required"`
	PersonInCharge  string `json:"person_in_charge" binding:"required"`
	Phone           string `json:"phone"`
	Email           string `json:"email"`
	TotalVisitor    int    `json:"total_visitor"`
	VisitDate       string `json:"visit_date"` // YYYY-MM-DD
	TimeSlot        string `json:"time_slot"`  // e.g. "09:00 WIB"
	RoomLocation    string `json:"room_location"`
	Purpose         string `json:"purpose" binding:"required"`
	VisitLetterPath string `json:"visit_letter_path"`
}

// List mengambil daftar rencana kunjungan kedinasan
func (h *VisitHandler) List(c *gin.Context) {
	db := config.DB
	query := db.Model(&model.VisitReservation{})

	status := c.Query("status")
	if status != "" && status != "all" {
		query = query.Where("status = ?", status)
	}

	search := c.Query("search")
	if search != "" {
		searchTerm := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(institution_name) LIKE ? OR LOWER(person_in_charge) LIKE ? OR LOWER(purpose) LIKE ?",
			searchTerm, searchTerm, searchTerm)
	}

	var visits []model.VisitReservation
	err := query.Order("visit_date ASC, id DESC").Find(&visits).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengambil daftar kunjungan: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   visits,
	})
}

// Create mencatat rencana kunjungan kedinasan baru (mendukung JSON & Multipart Form Upload Berkas Surat)
func (h *VisitHandler) Create(c *gin.Context) {
	var institution, pj, phone, email, purpose, room, timeSlot, visitDateStr, letterPath string
	var total int = 1

	contentType := c.GetHeader("Content-Type")
	if strings.Contains(contentType, "multipart/form-data") {
		institution = strings.TrimSpace(c.PostForm("institution_name"))
		pj = strings.TrimSpace(c.PostForm("person_in_charge"))
		phone = strings.TrimSpace(c.PostForm("phone"))
		email = strings.TrimSpace(c.PostForm("email"))
		purpose = strings.TrimSpace(c.PostForm("purpose"))
		room = strings.TrimSpace(c.PostForm("room_location"))
		timeSlot = strings.TrimSpace(c.PostForm("time_slot"))
		visitDateStr = strings.TrimSpace(c.PostForm("visit_date"))
		total, _ = strconv.Atoi(c.PostForm("total_visitor"))

		// Handle Upload Surat PDF / Gambar sebagai Base64 Data URL (kompatibel lokal & Vercel Serverless)
		file, err := c.FormFile("visit_letter")
		if err == nil && file != nil {
			ext := strings.ToLower(filepath.Ext(file.Filename))
			var mimeType string
			switch ext {
			case ".pdf":
				mimeType = "application/pdf"
			case ".jpg", ".jpeg":
				mimeType = "image/jpeg"
			case ".png":
				mimeType = "image/png"
			default:
				c.JSON(http.StatusBadRequest, gin.H{
					"status":  "error",
					"message": "Format surat kunjungan harus berupa PDF, JPG, atau PNG",
				})
				return
			}

			const maxLetterSize = 4 << 20 // 4 MB
			if file.Size > maxLetterSize {
				c.JSON(http.StatusBadRequest, gin.H{
					"status":  "error",
					"message": "Ukuran berkas surat kunjungan maksimal 4 MB",
				})
				return
			}

			src, err := file.Open()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"status":  "error",
					"message": "Gagal membaca berkas surat kunjungan: " + err.Error(),
				})
				return
			}
			data, readErr := io.ReadAll(io.LimitReader(src, maxLetterSize+1))
			_ = src.Close()
			if readErr != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"status":  "error",
					"message": "Gagal memproses berkas surat kunjungan: " + readErr.Error(),
				})
				return
			}
			if int64(len(data)) > maxLetterSize {
				c.JSON(http.StatusBadRequest, gin.H{
					"status":  "error",
					"message": "Ukuran berkas surat kunjungan maksimal 4 MB",
				})
				return
			}

			letterPath = "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(data)
		}
	} else {
		var req CreateVisitRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  "error",
				"message": "Validasi gagal: Nama instansi, penanggung jawab, dan keperluan wajib diisi",
			})
			return
		}
		institution = req.InstitutionName
		pj = req.PersonInCharge
		phone = req.Phone
		email = req.Email
		purpose = req.Purpose
		room = req.RoomLocation
		timeSlot = req.TimeSlot
		visitDateStr = req.VisitDate
		letterPath = req.VisitLetterPath
		total = req.TotalVisitor
	}

	if institution == "" || pj == "" || purpose == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Validasi gagal: Instansi, penanggung jawab, dan keperluan wajib diisi",
		})
		return
	}

	if total < 1 {
		total = 1
	}

	vDate := time.Now().AddDate(0, 0, 1) // Default besok
	if visitDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", visitDateStr); err == nil {
			vDate = parsed
		}
	}

	if timeSlot == "" {
		timeSlot = "09:00 WIB"
	}
	if room == "" {
		room = "Ruang Baca LION"
	}

	var userIDPtr *uint
	if authHeader := c.GetHeader("Authorization"); strings.HasPrefix(authHeader, "Bearer ") {
		tokenString := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		if claims, err := utils.ParseAccessToken(tokenString); err == nil {
			uid := claims.UserID
			userIDPtr = &uid
			if email == "" {
				email = claims.Email
			}
		}
	}

	visit := model.VisitReservation{
		UserID:          userIDPtr,
		InstitutionName: institution,
		PersonInCharge:  pj,
		Phone:           phone,
		Email:           email,
		TotalVisitor:    total,
		VisitDate:       vDate,
		TimeSlot:        timeSlot,
		RoomLocation:    room,
		Purpose:         purpose,
		VisitLetterPath: letterPath,
		Status:          "pending",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if err := config.DB.Create(&visit).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal menyimpan jadwal kunjungan: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Jadwal kunjungan baru berhasil ditambahkan",
		"data":    visit,
	})
}

// MyVisits mengambil daftar pengajuan kunjungan milik pengguna yang sedang login
func (h *VisitHandler) MyVisits(c *gin.Context) {
	db := config.DB
	userIDVal, _ := c.Get("user_id")
	userEmailVal, _ := c.Get("user_email")

	userID, _ := userIDVal.(uint)
	userEmail, _ := userEmailVal.(string)

	query := db.Model(&model.VisitReservation{})
	if userID > 0 && userEmail != "" {
		query = query.Where("user_id = ? OR LOWER(email) = LOWER(?)", userID, userEmail)
	} else if userID > 0 {
		query = query.Where("user_id = ?", userID)
	} else if userEmail != "" {
		query = query.Where("LOWER(email) = LOWER(?)", userEmail)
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

	var visits []model.VisitReservation
	if err := query.Order("created_at DESC, id DESC").Find(&visits).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengambil riwayat kunjungan Anda: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   visits,
	})
}

// Confirm memverifikasi jadwal kunjungan (HANYA AKTIF JIKA SURAT KUNJUNGAN TERSEDIA)
func (h *VisitHandler) Confirm(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID tidak valid"})
		return
	}

	var visit model.VisitReservation
	if err := config.DB.First(&visit, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Data kunjungan tidak ditemukan"})
		return
	}

	// Aturan PRD Wajib: Validasi Surat Kunjungan Sebelum Konfirmasi
	if strings.TrimSpace(visit.VisitLetterPath) == "" {
		c.JSON(http.StatusForbidden, gin.H{
			"status":  "error",
			"message": "Validasi Ditolak: Berkas Surat Kunjungan Kedinasan belum diunggah. Tombol konfirmasi hanya aktif setelah surat tersedia.",
		})
		return
	}

	visit.Status = "confirmed"
	visit.UpdatedAt = time.Now()
	if err := config.DB.Save(&visit).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal memperbarui status"})
		return
	}

	tglStr := fmt.Sprintf("%s (%s)", visit.VisitDate.Format("02 Jan 2006"), visit.TimeSlot)
	notifyVisitStatus(
		visit,
		"visit_confirmed",
		"Jadwal Kunjungan Disetujui",
		fmt.Sprintf("Permohonan kunjungan %s pada %s di %s telah diverifikasi dan disetujui. Mohon hadir 15 menit sebelum jadwal.", visit.InstitutionName, tglStr, visit.RoomLocation),
	)

	// Buat tautan konfirmasi WhatsApp ke Penanggung Jawab
	cleanPhone := strings.ReplaceAll(visit.Phone, "-", "")
	cleanPhone = strings.ReplaceAll(cleanPhone, " ", "")
	cleanPhone = strings.ReplaceAll(cleanPhone, "+", "")
	if strings.HasPrefix(cleanPhone, "0") {
		cleanPhone = "62" + cleanPhone[1:]
	}

	waText := fmt.Sprintf(
		"Yth. Bapak/Ibu %s (%s),\n\nPermohonan kunjungan kedinasan Anda di BPK RI Perwakilan Provinsi Lampung untuk agenda:\n*Keperluan:* %s\n*Jadwal:* %s\n*Ruangan:* %s\n\nStatus: *TELAH DISETUJUI & TERKONFIRMASI*.\nSurat tugas telah diverifikasi oleh Pustakawan Admin. Mohon hadir 15 menit sebelum jadwal acara dimulai.\n\nTerima kasih.\n_Subbagian Humas BPK RI Perwakilan Lampung_",
		visit.PersonInCharge, visit.InstitutionName, visit.Purpose, tglStr, visit.RoomLocation,
	)
	waLink := fmt.Sprintf("https://wa.me/%s?text=%s", cleanPhone, url.QueryEscape(waText))

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Kunjungan dari %s berhasil diverifikasi dan disetujui.", visit.InstitutionName),
		"data":    visit,
		"wa_link": waLink,
	})
}

// Reject menolak permohonan kunjungan
func (h *VisitHandler) Reject(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID tidak valid"})
		return
	}

	var visit model.VisitReservation
	if err := config.DB.First(&visit, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Data kunjungan tidak ditemukan"})
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&req)

	visit.Status = "rejected"
	if req.Reason != "" {
		visit.Notes = "Alasan penolakan: " + req.Reason
	} else {
		visit.Notes = "Jadwal ruangan penuh pada waktu yang diajukan"
	}
	visit.UpdatedAt = time.Now()

	if err := config.DB.Save(&visit).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menolak kunjungan"})
		return
	}

	notifyVisitStatus(
		visit,
		"visit_rejected",
		"Jadwal Kunjungan Ditolak",
		fmt.Sprintf("Permohonan kunjungan %s pada %s belum dapat disetujui. %s", visit.InstitutionName, visit.VisitDate.Format("02 Jan 2006"), visit.Notes),
	)

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Pengajuan kunjungan dari %s telah ditolak.", visit.InstitutionName),
		"data":    visit,
	})
}

func notifyVisitStatus(visit model.VisitReservation, stage, title, message string) {
	var targetUserID uint
	if visit.UserID != nil && *visit.UserID > 0 {
		targetUserID = *visit.UserID
	} else if email := strings.TrimSpace(strings.ToLower(visit.Email)); email != "" {
		var user model.User
		if err := config.DB.Where("LOWER(email) = ?", email).First(&user).Error; err == nil {
			targetUserID = user.ID
		}
	}
	if targetUserID == 0 {
		return
	}
	notif := model.Notification{
		UserID:        targetUserID,
		ReminderStage: stage,
		Title:         title,
		Message:       message,
		IsRead:        false,
		CreatedAt:     time.Now(),
	}
	_ = config.DB.Create(&notif).Error
}

// Delete menghapus agenda permohonan kunjungan
func (h *VisitHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID tidak valid"})
		return
	}

	var visit model.VisitReservation
	if err := config.DB.First(&visit, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Data kunjungan tidak ditemukan"})
		return
	}

	if err := config.DB.Delete(&visit).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menghapus kunjungan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Agenda kunjungan berhasil dihapus dari database.",
	})
}

// CancelMyVisit membatalkan pengajuan kunjungan yang masih pending milik pengguna yang sedang login
func (h *VisitHandler) CancelMyVisit(c *gin.Context) {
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
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID kunjungan tidak valid"})
		return
	}

	var visit model.VisitReservation
	if err := config.DB.First(&visit, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Data kunjungan tidak ditemukan"})
		return
	}

	isOwner := (visit.UserID != nil && *visit.UserID == userID) ||
		(userEmail != "" && strings.EqualFold(strings.TrimSpace(visit.Email), strings.TrimSpace(userEmail)))
	if !isOwner {
		c.JSON(http.StatusForbidden, gin.H{"status": "error", "message": "Anda tidak memiliki izin membatalkan kunjungan ini"})
		return
	}

	if visit.Status != "pending" {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Hanya pengajuan kunjungan yang masih menunggu persetujuan yang dapat dibatalkan"})
		return
	}

	if err := config.DB.Delete(&visit).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal membatalkan jadwal kunjungan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Pengajuan jadwal kunjungan berhasil dibatalkan.",
	})
}

// GetLetter mencetak Surat Permohonan Kunjungan Kedinasan berformat cetak A4
func (h *VisitHandler) GetLetter(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID kunjungan tidak valid"})
		return
	}

	var visit model.VisitReservation
	if err := config.DB.First(&visit, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Data kunjungan tidak ditemukan"})
		return
	}

	format := c.DefaultQuery("format", "html")
	if format == "json" {
		c.JSON(http.StatusOK, gin.H{"status": "success", "data": visit})
		return
	}

	instansi := html.EscapeString(visit.InstitutionName)
	if instansi == "" {
		instansi = "INSTANSI PEMOHON"
	}
	purpose := html.EscapeString(visit.Purpose)
	if purpose == "" {
		purpose = "Riset/Studi Banding"
	}
	timeSlot := html.EscapeString(visit.TimeSlot)
	if timeSlot == "" {
		timeSlot = "09:00 WIB"
	}
	room := html.EscapeString(visit.RoomLocation)
	if room == "" {
		room = "Ruang Baca LION"
	}
	pic := html.EscapeString(visit.PersonInCharge)
	if pic == "" {
		pic = "-"
	}

	jadwalStr := fmt.Sprintf("%s (%s)", visit.VisitDate.Format("02 January 2006"), timeSlot)
	nomorAgenda := fmt.Sprintf("REG-KNJ/%d/BPK-LPG/2026", visit.ID)
	ttd := fmt.Sprintf("%s (%s)", pic, instansi)

	letterHTML := fmt.Sprintf(`<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="utf-8">
  <title>Surat Permohonan Kunjungan Kedinasan • %s</title>
  <style>
    @page { size: A4 portrait; margin: 15mm; }
    body { font-family: 'Times New Roman', serif; color: #111; line-height: 1.25; margin: 0; padding: 16px; }
    .header { text-align: center; border-bottom: 3px double #000; padding-bottom: 10px; margin-bottom: 18px; }
    .header h2 { font-size: 15pt; margin: 0; text-transform: uppercase; font-weight: bold; }
    .header p { font-size: 10.5pt; margin: 4px 0 2px 0; }
    .header span { font-size: 9.5pt; font-family: monospace; color: #555; }
    .recipient { margin-bottom: 14px; font-size: 11pt; }
    .body-text { text-align: justify; margin: 10px 0; font-size: 11pt; }
    .info-box { border: 1px solid #bbb; background: #fdfdfd; padding: 10px 14px; margin: 14px 0; border-radius: 6px; }
    .info-table { width: 100%%; border-collapse: collapse; font-size: 10.5pt; }
    .info-table td { padding: 4px 4px; vertical-align: top; }
    .info-table td.label { width: 32%%; font-weight: bold; color: #333; }
    .info-table td.colon { width: 3%%; text-align: center; }
    .sign-box { width: 100%%; margin-top: 32px; text-align: right; font-size: 11pt; page-break-inside: avoid; }
    .sign-box .role { color: #333; margin-bottom: 48px; }
    .sign-box .name { font-weight: bold; border-bottom: 1px solid #111; display: inline-block; padding-bottom: 2px; }
    @media print {
      body { padding: 0; }
      .no-print { display: none; }
    }
  </style>
</head>
<body>
  <div class="no-print" style="margin-bottom: 16px; text-align: right;">
    <button onclick="window.print()" style="padding: 8px 18px; background: #800000; color: #fff; font-weight: bold; border: none; border-radius: 6px; cursor: pointer;">
      🖨️ Cetak Surat A4
    </button>
  </div>

  <div class="header">
    <h2>%s</h2>
    <p>Perihal: Permohonan Kunjungan &amp; Audiensi Perpustakaan - %s</p>
    <span>Nomor Agenda: %s</span>
  </div>

  <div class="recipient">
    Kepada Yth.<br>
    <strong>Kepala BPK RI Perwakilan Provinsi Lampung</strong><br>
    c.q. Pengelola Perpustakaan LION<br>
    di Bandar Lampung
  </div>

  <p class="body-text">
    Dengan hormat, sehubungan dengan program penguatan literasi akuntabilitas pengelolaan keuangan dan riset tata kelola perpustakaan digital, kami bermaksud mengajukan permohonan kunjungan audiensi kedinasan yang direncanakan pada:
  </p>

  <div class="info-box">
    <table class="info-table">
      <tr>
        <td class="label">Tanggal &amp; Waktu</td>
        <td class="colon">:</td>
        <td><strong>%s</strong></td>
      </tr>
      <tr>
        <td class="label">Lokasi / Ruangan</td>
        <td class="colon">:</td>
        <td><strong>%s</strong></td>
      </tr>
      <tr>
        <td class="label">Penanggung Jawab</td>
        <td class="colon">:</td>
        <td><strong>%s</strong></td>
      </tr>
      <tr>
        <td class="label">Keperluan</td>
        <td class="colon">:</td>
        <td><strong>%s</strong></td>
      </tr>
    </table>
  </div>

  <p class="body-text">
    Demikian surat permohonan kunjungan ini kami sampaikan, atas perhatian dan kerja sama yang baik kami haturkan terima kasih.
  </p>

  <div class="sign-box">
    <div class="role">Tertanda Penanggung Jawab Pemohon,</div>
    <div class="name">%s</div>
  </div>
</body>
</html>`,
		nomorAgenda,
		instansi,
		purpose,
		nomorAgenda,
		jadwalStr,
		room,
		pic,
		purpose,
		ttd,
	)

	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(letterHTML))
}

// Export mengunduh agenda kunjungan ke format Excel (.xlsx)
func (h *VisitHandler) Export(c *gin.Context) {
	var visits []model.VisitReservation
	err := config.DB.Order("visit_date ASC").Find(&visits).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal membaca agenda"})
		return
	}

	f := excelize.NewFile()
	defer f.Close()

	sheetName := "Jadwal Kunjungan"
	f.SetSheetName("Sheet1", sheetName)

	titleStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 13, Color: "800000"},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})
	headerTableStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF", Size: 10},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"800000"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	leftStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 9},
		Alignment: &excelize.Alignment{Vertical: "center"},
	})
	centerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 9},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})

	_ = f.MergeCell(sheetName, "A1", "G1")
	_ = f.SetCellValue(sheetName, "A1", "AGENDA KUNJUNGAN KEDINASAN • BPK RI PERWAKILAN PROVINSI LAMPUNG")
	_ = f.SetCellStyle(sheetName, "A1", "G1", titleStyle)

	headers := []string{"NO", "INSTANSI / LEMBAGA", "PENANGGUNG JAWAB", "KEPERLUAN", "JADWAL & WAKTU", "RUANGAN", "STATUS"}
	cols := []string{"A", "B", "C", "D", "E", "F", "G"}
	for i, h := range headers {
		cell := fmt.Sprintf("%s3", cols[i])
		_ = f.SetCellValue(sheetName, cell, h)
		_ = f.SetCellStyle(sheetName, cell, cell, headerTableStyle)
	}

	for idx, v := range visits {
		rowNum := 4 + idx
		statusLabel := "Menunggu Verifikasi"
		if v.Status == "confirmed" {
			statusLabel = "Terkonfirmasi (Disetujui)"
		} else if v.Status == "rejected" {
			statusLabel = "Ditolak"
		}

		jadwal := fmt.Sprintf("%s (%s)", v.VisitDate.Format("02/01/2006"), v.TimeSlot)

		_ = f.SetCellValue(sheetName, fmt.Sprintf("A%d", rowNum), idx+1)
		_ = f.SetCellValue(sheetName, fmt.Sprintf("B%d", rowNum), v.InstitutionName)
		_ = f.SetCellValue(sheetName, fmt.Sprintf("C%d", rowNum), v.PersonInCharge)
		_ = f.SetCellValue(sheetName, fmt.Sprintf("D%d", rowNum), v.Purpose)
		_ = f.SetCellValue(sheetName, fmt.Sprintf("E%d", rowNum), jadwal)
		_ = f.SetCellValue(sheetName, fmt.Sprintf("F%d", rowNum), v.RoomLocation)
		_ = f.SetCellValue(sheetName, fmt.Sprintf("G%d", rowNum), statusLabel)

		_ = f.SetCellStyle(sheetName, fmt.Sprintf("A%d", rowNum), fmt.Sprintf("A%d", rowNum), centerStyle)
		_ = f.SetCellStyle(sheetName, fmt.Sprintf("B%d", rowNum), fmt.Sprintf("B%d", rowNum), leftStyle)
		_ = f.SetCellStyle(sheetName, fmt.Sprintf("C%d", rowNum), fmt.Sprintf("C%d", rowNum), leftStyle)
		_ = f.SetCellStyle(sheetName, fmt.Sprintf("D%d", rowNum), fmt.Sprintf("D%d", rowNum), leftStyle)
		_ = f.SetCellStyle(sheetName, fmt.Sprintf("E%d", rowNum), fmt.Sprintf("E%d", rowNum), centerStyle)
		_ = f.SetCellStyle(sheetName, fmt.Sprintf("F%d", rowNum), fmt.Sprintf("F%d", rowNum), leftStyle)
		_ = f.SetCellStyle(sheetName, fmt.Sprintf("G%d", rowNum), fmt.Sprintf("G%d", rowNum), centerStyle)
	}

	_ = f.SetColWidth(sheetName, "A", "A", 6)
	_ = f.SetColWidth(sheetName, "B", "B", 35)
	_ = f.SetColWidth(sheetName, "C", "C", 28)
	_ = f.SetColWidth(sheetName, "D", "D", 32)
	_ = f.SetColWidth(sheetName, "E", "E", 24)
	_ = f.SetColWidth(sheetName, "F", "F", 24)
	_ = f.SetColWidth(sheetName, "G", "G", 22)

	filename := fmt.Sprintf("Laporan_Jadwal_Kunjungan_%s.xlsx", time.Now().Format("20060102_150405"))
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Header("Content-Transfer-Encoding", "binary")

	_ = f.Write(c.Writer)
}
