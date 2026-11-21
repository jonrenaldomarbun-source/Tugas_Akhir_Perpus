package handler

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"CMS/config"
	"CMS/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

type ReportHandler struct{}

func NewReportHandler() *ReportHandler {
	return &ReportHandler{}
}

// ExportMultiSheet menghasilkan laporan terpadu Excel 5-Sheet (PRD Page 12)
func (h *ReportHandler) ExportMultiSheet(c *gin.Context) {
	db := config.DB

	f := excelize.NewFile()
	defer f.Close()

	// 5-Sheet Name Definisi PRD:
	// Sheet 1: Summary & Rekap Rating
	// Sheet 2: Sirkulasi Aktif
	// Sheet 3: Riwayat Pengembalian
	// Sheet 4: Rekap Kunjungan
	// Sheet 5: Buku Tamu Presensi

	sheet1 := "Ringkasan & Rating IKP"
	sheet2 := "Sirkulasi Aktif"
	sheet3 := "Riwayat Pengembalian"
	sheet4 := "Rekap Kunjungan"
	sheet5 := "Buku Tamu Presensi"

	f.SetSheetName("Sheet1", sheet1)
	f.NewSheet(sheet2)
	f.NewSheet(sheet3)
	f.NewSheet(sheet4)
	f.NewSheet(sheet5)

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF", Size: 10},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"800000"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	titleStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 12, Color: "800000"},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})

	// === SHEET 1: Summary & Rekap Rating ===
	var surveys []model.Survey
	db.Order("created_at DESC").Find(&surveys)
	var activeBorrows, overdueCount, totalBooks, faceAttCount, manualAttCount int64
	db.Model(&model.Booking{}).Where("status = ?", "borrowed").Count(&activeBorrows)
	db.Model(&model.Booking{}).Where("status = ?", "overdue").Count(&overdueCount)
	db.Model(&model.Book{}).Count(&totalBooks)
	db.Model(&model.Attendance{}).Where("verification_method = ?", "face_recognition").Count(&faceAttCount)
	db.Model(&model.Attendance{}).Where("verification_method != ?", "face_recognition").Count(&manualAttCount)

	_ = f.MergeCell(sheet1, "A1", "D1")
	_ = f.SetCellValue(sheet1, "A1", "RINGKASAN AKUNTABILITAS KINERJA & INDEKS KEPUASAN (PORTAL LION)")
	_ = f.SetCellStyle(sheet1, "A1", "D1", titleStyle)

	metrics := [][]interface{}{
		{"Indikator Kinerja Utama", "Nilai Real-Time", "Keterangan"},
		{"Total Koleksi Judul Buku Fisik", totalBooks, "Koleksi Aktif BPK Lampung"},
		{"Peminjaman Buku Aktif", activeBorrows, "Sedang dipinjam pemustaka"},
		{"Peringatan Keterlambatan (>21 Hari)", overdueCount, "Perlu pengiriman teguran"},
		{"Presensi Gerbang Face Recognition", faceAttCount, "Verifikasi biometrik otomatis"},
		{"Presensi Manual Resepsionis", manualAttCount, "Buku tamu resepsionis TU"},
		{"Total Responden Survei Kepuasan", len(surveys), "Ulasan masuk"},
	}
	for rIdx, row := range metrics {
		rowNum := rIdx + 3
		for cIdx, val := range row {
			cell := fmt.Sprintf("%c%d", 'A'+cIdx, rowNum)
			_ = f.SetCellValue(sheet1, cell, val)
			if rIdx == 0 {
				_ = f.SetCellStyle(sheet1, cell, cell, headerStyle)
			}
		}
	}
	_ = f.SetColWidth(sheet1, "A", "A", 36)
	_ = f.SetColWidth(sheet1, "B", "B", 18)
	_ = f.SetColWidth(sheet1, "C", "C", 32)

	// === SHEET 2: Sirkulasi Aktif ===
	var activeBookings []model.Booking
	db.Preload("Book").Where("status != ?", "returned").Order("due_date ASC").Find(&activeBookings)
	_ = f.SetCellValue(sheet2, "A1", "LAPORAN SIRKULASI AKTIF (SEDANG DIPINJAM & OVERDUE)")
	headers2 := []string{"NO", "NO RESI", "PEMINJAM", "TELEPON / WA", "EMAIL", "KODE BUKU", "JUDUL BUKU", "TGL PINJAM", "BATAS 21 HARI", "STATUS"}
	for i, h := range headers2 {
		cell := fmt.Sprintf("%c3", 'A'+i)
		_ = f.SetCellValue(sheet2, cell, h)
		_ = f.SetCellStyle(sheet2, cell, cell, headerStyle)
	}
	for i, b := range activeBookings {
		rNum := i + 4
		st := "Sedang Dipinjam"
		if b.Status == "overdue" {
			st = "Lewat 21 Hari"
		}
		_ = f.SetCellValue(sheet2, fmt.Sprintf("A%d", rNum), i+1)
		_ = f.SetCellValue(sheet2, fmt.Sprintf("B%d", rNum), b.ReceiptNumber)
		_ = f.SetCellValue(sheet2, fmt.Sprintf("C%d", rNum), b.BorrowerName)
		_ = f.SetCellValue(sheet2, fmt.Sprintf("D%d", rNum), b.BorrowerPhone)
		_ = f.SetCellValue(sheet2, fmt.Sprintf("E%d", rNum), b.BorrowerEmail)
		_ = f.SetCellValue(sheet2, fmt.Sprintf("F%d", rNum), b.Book.BmnCode)
		_ = f.SetCellValue(sheet2, fmt.Sprintf("G%d", rNum), b.Book.Title)
		_ = f.SetCellValue(sheet2, fmt.Sprintf("H%d", rNum), b.BorrowDate.Format("02/01/2006"))
		_ = f.SetCellValue(sheet2, fmt.Sprintf("I%d", rNum), b.DueDate.Format("02/01/2006"))
		_ = f.SetCellValue(sheet2, fmt.Sprintf("J%d", rNum), st)
	}
	_ = f.SetColWidth(sheet2, "A", "A", 6)
	_ = f.SetColWidth(sheet2, "B", "B", 22)
	_ = f.SetColWidth(sheet2, "C", "C", 22)
	_ = f.SetColWidth(sheet2, "D", "D", 16)
	_ = f.SetColWidth(sheet2, "E", "E", 26)
	_ = f.SetColWidth(sheet2, "F", "F", 14)
	_ = f.SetColWidth(sheet2, "G", "G", 35)
	_ = f.SetColWidth(sheet2, "H", "I", 14)
	_ = f.SetColWidth(sheet2, "J", "J", 18)

	// === SHEET 3: Riwayat Pengembalian ===
	var returnedBookings []model.Booking
	db.Preload("Book").Where("status = ?", "returned").Order("return_date DESC").Find(&returnedBookings)
	_ = f.SetCellValue(sheet3, "A1", "RIWAYAT PUSTAKA YANG TELAH DIKEMBALIKAN")
	headers3 := []string{"NO", "NO RESI", "PEMINJAM", "KODE BUKU", "JUDUL BUKU", "TGL PINJAM", "TGL KEMBALI", "STATUS"}
	for i, h := range headers3 {
		cell := fmt.Sprintf("%c3", 'A'+i)
		_ = f.SetCellValue(sheet3, cell, h)
		_ = f.SetCellStyle(sheet3, cell, cell, headerStyle)
	}
	for i, b := range returnedBookings {
		rNum := i + 4
		retStr := "-"
		if b.ReturnDate != nil {
			retStr = b.ReturnDate.Format("02/01/2006 15:04")
		}
		_ = f.SetCellValue(sheet3, fmt.Sprintf("A%d", rNum), i+1)
		_ = f.SetCellValue(sheet3, fmt.Sprintf("B%d", rNum), b.ReceiptNumber)
		_ = f.SetCellValue(sheet3, fmt.Sprintf("C%d", rNum), b.BorrowerName)
		_ = f.SetCellValue(sheet3, fmt.Sprintf("D%d", rNum), b.Book.BmnCode)
		_ = f.SetCellValue(sheet3, fmt.Sprintf("E%d", rNum), b.Book.Title)
		_ = f.SetCellValue(sheet3, fmt.Sprintf("F%d", rNum), b.BorrowDate.Format("02/01/2006"))
		_ = f.SetCellValue(sheet3, fmt.Sprintf("G%d", rNum), retStr)
		_ = f.SetCellValue(sheet3, fmt.Sprintf("H%d", rNum), "Sudah Dikembalikan")
	}
	_ = f.SetColWidth(sheet3, "A", "A", 6)
	_ = f.SetColWidth(sheet3, "B", "B", 22)
	_ = f.SetColWidth(sheet3, "C", "C", 22)
	_ = f.SetColWidth(sheet3, "D", "D", 14)
	_ = f.SetColWidth(sheet3, "E", "E", 35)
	_ = f.SetColWidth(sheet3, "F", "G", 18)
	_ = f.SetColWidth(sheet3, "H", "H", 20)

	// === SHEET 4: Rekap Kunjungan ===
	var visits []model.VisitReservation
	db.Order("visit_date ASC").Find(&visits)
	_ = f.SetCellValue(sheet4, "A1", "REKAPITULASI AGENDA KUNJUNGAN KEDINASAN INSTANSI")
	headers4 := []string{"NO", "INSTANSI", "PENANGGUNG JAWAB", "KEPERLUAN", "TANGGAL & WAKTU", "RUANGAN", "STATUS"}
	for i, h := range headers4 {
		cell := fmt.Sprintf("%c3", 'A'+i)
		_ = f.SetCellValue(sheet4, cell, h)
		_ = f.SetCellStyle(sheet4, cell, cell, headerStyle)
	}
	for i, v := range visits {
		rNum := i + 4
		st := "Menunggu Verifikasi"
		if v.Status == "confirmed" {
			st = "Terkonfirmasi"
		} else if v.Status == "rejected" {
			st = "Ditolak"
		}
		_ = f.SetCellValue(sheet4, fmt.Sprintf("A%d", rNum), i+1)
		_ = f.SetCellValue(sheet4, fmt.Sprintf("B%d", rNum), v.InstitutionName)
		_ = f.SetCellValue(sheet4, fmt.Sprintf("C%d", rNum), v.PersonInCharge)
		_ = f.SetCellValue(sheet4, fmt.Sprintf("D%d", rNum), v.Purpose)
		_ = f.SetCellValue(sheet4, fmt.Sprintf("E%d", rNum), fmt.Sprintf("%s (%s)", v.VisitDate.Format("02/01/2006"), v.TimeSlot))
		_ = f.SetCellValue(sheet4, fmt.Sprintf("F%d", rNum), v.RoomLocation)
		_ = f.SetCellValue(sheet4, fmt.Sprintf("G%d", rNum), st)
	}
	_ = f.SetColWidth(sheet4, "A", "A", 6)
	_ = f.SetColWidth(sheet4, "B", "B", 35)
	_ = f.SetColWidth(sheet4, "C", "C", 26)
	_ = f.SetColWidth(sheet4, "D", "D", 30)
	_ = f.SetColWidth(sheet4, "E", "E", 24)
	_ = f.SetColWidth(sheet4, "F", "F", 24)
	_ = f.SetColWidth(sheet4, "G", "G", 20)

	// === SHEET 5: Buku Tamu Presensi ===
	var attendances []model.Attendance
	db.Order("checkin_time DESC").Find(&attendances)
	_ = f.SetCellValue(sheet5, "A1", "LOG PRESENSI KEHADIRAN PEMUSTAKA")
	headers5 := []string{"NO", "NAMA PEMUSTAKA", "INSTANSI", "TIPE", "NIP / NIDN", "METODE PRESENSI", "WAKTU CHECK-IN"}
	for i, h := range headers5 {
		cell := fmt.Sprintf("%c3", 'A'+i)
		_ = f.SetCellValue(sheet5, cell, h)
		_ = f.SetCellStyle(sheet5, cell, cell, headerStyle)
	}
	for i, a := range attendances {
		rNum := i + 4
		tp := "Internal BPK"
		if a.VisitorType == "external" {
			tp = "Eksternal"
		}
		_ = f.SetCellValue(sheet5, fmt.Sprintf("A%d", rNum), i+1)
		_ = f.SetCellValue(sheet5, fmt.Sprintf("B%d", rNum), a.VisitorName)
		_ = f.SetCellValue(sheet5, fmt.Sprintf("C%d", rNum), a.Institution)
		_ = f.SetCellValue(sheet5, fmt.Sprintf("D%d", rNum), tp)
		_ = f.SetCellValue(sheet5, fmt.Sprintf("E%d", rNum), a.NipNik)
		_ = f.SetCellValue(sheet5, fmt.Sprintf("F%d", rNum), a.VerificationMethod)
		_ = f.SetCellValue(sheet5, fmt.Sprintf("G%d", rNum), a.CheckinTime.Format("02/01/2006 15:04 WIB"))
	}
	_ = f.SetColWidth(sheet5, "A", "A", 6)
	_ = f.SetColWidth(sheet5, "B", "B", 30)
	_ = f.SetColWidth(sheet5, "C", "C", 32)
	_ = f.SetColWidth(sheet5, "D", "D", 16)
	_ = f.SetColWidth(sheet5, "E", "E", 24)
	_ = f.SetColWidth(sheet5, "F", "F", 22)
	_ = f.SetColWidth(sheet5, "G", "G", 24)

	filename := fmt.Sprintf("Bundel_Laporan_Terpadu_5Sheet_%s.xlsx", time.Now().Format("20060102_150405"))
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Header("Content-Transfer-Encoding", "binary")

	_ = f.Write(c.Writer)
}

// PrintA4Report menghasilkan halaman cetak resmi berstandar A4 dengan kop dinas BPK RI
func (h *ReportHandler) PrintA4Report(c *gin.Context) {
	module := c.Param("module")
	db := config.DB

	nowStr := time.Now().Format("02 January 2006")
	timeNowStr := time.Now().Format("02 Jan 2006, 15:04 WIB")

	var reportTitle string
	var tableHeaderHTML string
	var tableRowsHTML string

	switch module {
	case "attendances":
		reportTitle = "REKAPITULASI BUKU TAMU & PRESENSI PEMUSTAKA"
		tableHeaderHTML = `<tr><th>No</th><th>Nama Pemustaka</th><th>Instansi</th><th>Tipe</th><th>NIP / Identitas</th><th>Metode</th><th>Waktu Check-In</th></tr>`
		var items []model.Attendance
		db.Order("checkin_time DESC").Limit(50).Find(&items)
		for idx, it := range items {
			tipe := "Internal BPK"
			if it.VisitorType == "external" {
				tipe = "Eksternal"
			}
			tableRowsHTML += fmt.Sprintf(`<tr><td align="center">%d</td><td><strong>%s</strong></td><td>%s</td><td align="center">%s</td><td align="center">%s</td><td align="center">%s</td><td align="center">%s</td></tr>`,
				idx+1, it.VisitorName, it.Institution, tipe, it.NipNik, it.VerificationMethod, it.CheckinTime.Format("02/01/2006 15:04"))
		}

	case "bookings":
		reportTitle = "REKAPITULASI SIRKULASI & PEMINJAMAN BUKU FISIK (21 HARI)"
		tableHeaderHTML = `<tr><th>No</th><th>No. Resi</th><th>Nama Peminjam</th><th>Kontak / Email</th><th>Kode Buku</th><th>Judul Buku</th><th>Batas 21 Hari</th><th>Status</th></tr>`
		var items []model.Booking
		db.Preload("Book").Order("borrow_date DESC").Limit(50).Find(&items)
		for idx, it := range items {
			st := "Dipinjam"
			if it.Status == "returned" {
				st = "Dikembalikan"
			} else if it.Status == "overdue" {
				st = "Terlambat"
			}
			tableRowsHTML += fmt.Sprintf(`<tr><td align="center">%d</td><td align="center">%s</td><td><strong>%s</strong></td><td>%s<br><small>%s</small></td><td align="center">%s</td><td>%s</td><td align="center">%s</td><td align="center">%s</td></tr>`,
				idx+1, it.ReceiptNumber, it.BorrowerName, it.BorrowerPhone, it.BorrowerEmail, it.Book.BmnCode, it.Book.Title, it.DueDate.Format("02/01/2006"), st)
		}

	case "visits":
		reportTitle = "AGENDA RESERVASI KUNJUNGAN KEDINASAN PERPUSTAKAAN"
		tableHeaderHTML = `<tr><th>No</th><th>Instansi Pemohon</th><th>Penanggung Jawab</th><th>Keperluan</th><th>Jadwal</th><th>Ruangan</th><th>Status</th></tr>`
		var items []model.VisitReservation
		db.Order("visit_date ASC").Limit(50).Find(&items)
		for idx, it := range items {
			tableRowsHTML += fmt.Sprintf(`<tr><td align="center">%d</td><td><strong>%s</strong></td><td>%s</td><td>%s</td><td align="center">%s (%s)</td><td>%s</td><td align="center">%s</td></tr>`,
				idx+1, it.InstitutionName, it.PersonInCharge, it.Purpose, it.VisitDate.Format("02/01/2006"), it.TimeSlot, it.RoomLocation, it.Status)
		}

	case "surveys":
		reportTitle = "HASIL INDEKS KEPUASAN PEMUSTAKA (IKP) SISTEM 5-EMOJI"
		tableHeaderHTML = `<tr><th>No</th><th>Nama Responden</th><th>Kategori</th><th>Rating Emoji (1-5)</th><th>Saran & Masukan</th><th>Waktu</th></tr>`
		var items []model.Survey
		db.Order("created_at DESC").Limit(50).Find(&items)
		for idx, it := range items {
			saran := it.FeedbackText
			if saran == "" {
				saran = "-"
			}
			tableRowsHTML += fmt.Sprintf(`<tr><td align="center">%d</td><td><strong>%s</strong></td><td align="center">%s</td><td align="center">%d / 5.0</td><td>%s</td><td align="center">%s</td></tr>`,
				idx+1, it.VisitorName, it.VisitorType, it.RatingEmoji, saran, it.CreatedAt.Format("02/01/2006 15:04"))
		}

	default:
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Modul laporan tidak dikenal"})
		return
	}

	htmlContent := fmt.Sprintf(`<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="utf-8">
  <title>%s • BPK RI Perwakilan Lampung</title>
  <style>
    @page { size: A4 portrait; margin: 15mm; }
    body { font-family: 'Times New Roman', serif; color: #111; line-height: 1.4; margin: 0; padding: 15px; }
    .header { text-align: center; border-bottom: 3px double #000; padding-bottom: 10px; margin-bottom: 18px; }
    .header h2 { font-size: 15pt; margin: 0; text-transform: uppercase; font-weight: bold; }
    .header h3 { font-size: 13pt; margin: 3px 0; font-weight: bold; }
    .header p { font-size: 9.5pt; margin: 2px 0; font-style: italic; }
    .title-box { text-align: center; margin-bottom: 18px; }
    .title-box h4 { font-size: 12pt; text-decoration: underline; margin: 0; text-transform: uppercase; }
    .title-box span { font-size: 9.5pt; color: #444; }
    table.data-table { width: 100%%; border-collapse: collapse; font-size: 9pt; margin-bottom: 24px; }
    table.data-table th, table.data-table td { border: 1px solid #333; padding: 5px 6px; }
    table.data-table th { background: #f0eded; font-weight: bold; text-transform: uppercase; }
    .sign-table { width: 100%%; margin-top: 30px; font-size: 10pt; }
    .sign-table td { width: 50%%; text-align: center; vertical-align: top; }
    .stamp-badge { display: inline-block; border: 1.5px solid #800000; color: #800000; padding: 3px 10px; font-weight: bold; font-size: 8pt; border-radius: 4px; margin-top: 6px; }
    @media print {
      body { padding: 0; }
      .no-print { display: none; }
    }
  </style>
</head>
<body>
  <div class="no-print" style="margin-bottom: 16px; text-align: right;">
    <button onclick="window.print()" style="padding: 8px 18px; background: #800000; color: #fff; font-weight: bold; border: none; border-radius: 6px; cursor: pointer;">
      🖨️ Cetak Dokumen A4
    </button>
  </div>

  <div class="header">
    <h2>BADAN PEMERIKSA KEUANGAN REPUBLIK INDONESIA</h2>
    <h3>PERWAKILAN PROVINSI LAMPUNG</h3>
    <p>Jl. Pangeran Emir M. Noer No. 11 B, Telukbetung Utara, Bandar Lampung — Telepon: (0721) 486801</p>
    <p>Sistem Informasi Kepustakaan Digital LION (Library On haNd)</p>
  </div>

  <div class="title-box">
    <h4>%s</h4>
    <span>Dicetak otomatis pada: %s</span>
  </div>

  <table class="data-table">
    <thead>%s</thead>
    <tbody>%s</tbody>
  </table>

  <table class="sign-table">
    <tr>
      <td>
        Mengetahui,<br>
        Kepala Subbagian Humas & TI,<br><br><br><br>
        <strong>(Drs. Hendrawan Saputra, M.Si.)</strong><br>
        <small>NIP. 19780512 200212 1 002</small>
      </td>
      <td>
        Bandar Lampung, %s<br>
        Pustakawan Ahli / Pengelola LION,<br><br><br><br>
        <span class="stamp-badge">DOKUMEN RESMI TERVERIFIKASI</span><br>
        <strong>(Anton Sujarwo, S.Sos.)</strong><br>
        <small>NIP. 19880412 201101 1 003</small>
      </td>
    </tr>
  </table>
</body>
</html>`,
		reportTitle, reportTitle, timeNowStr, tableHeaderHTML, tableRowsHTML, nowStr,
	)

	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(htmlContent))
}

// ListArchives mengambil daftar arsip rekapitulasi bulan-bulan lalu
func (h *ReportHandler) ListArchives(c *gin.Context) {
	var archives []model.MonthlyArchive
	err := config.DB.Order("period_month DESC").Find(&archives).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal membaca arsip"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   archives,
	})
}

// ExportArchive mengunduh rekap arsip bulanan spesifik ke format CSV
func (h *ReportHandler) ExportArchive(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID arsip tidak valid"})
		return
	}

	var archive model.MonthlyArchive
	if err := config.DB.First(&archive, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Data arsip tidak ditemukan"})
		return
	}

	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	_ = writer.Write([]string{"NO", "PERIODE ARSIP", "STATUS", "TOTAL AKTIVITAS TERSIMPAN", "WAKTU PENGARSIPAN", "KETERANGAN"})
	_ = writer.Write([]string{
		"1",
		archive.PeriodLabel,
		archive.Status,
		strconv.Itoa(archive.TotalActivities),
		archive.ArchivedAt.Format("02 Jan 2006, 15:04 WIB"),
		"Arsip rekapitulasi bulanan resmi terverifikasi sistem LION CMS BPK RI Lampung",
	})
	writer.Flush()

	filename := fmt.Sprintf("Rekap_Arsip_%s.csv", archive.PeriodMonth)
	c.Header("Content-Type", "text/csv; charset=UTF-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Data(http.StatusOK, "text/csv; charset=UTF-8", buf.Bytes())
}

// DeleteArchive menghapus satu baris riwayat arsip bulanan
func (h *ReportHandler) DeleteArchive(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID arsip tidak valid"})
		return
	}

	if err := config.DB.Delete(&model.MonthlyArchive{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menghapus arsip"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Data arsip rekapitulasi bulanan berhasil dihapus",
	})
}

// GenerateArchive membuat snapshot arsip bulanan baru berdasarkan data transaksi terkini di database
func (h *ReportHandler) GenerateArchive(c *gin.Context) {
	db := config.DB
	now := time.Now()

	monthParam := c.DefaultQuery("month", now.Format("2006-01"))
	parsedDate, err := time.Parse("2006-01", monthParam)
	if err != nil {
		parsedDate = now
		monthParam = now.Format("2006-01")
	}

	monthNames := []string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}
	label := fmt.Sprintf("%s %d", monthNames[parsedDate.Month()-1], parsedDate.Year())

	// Hitung akumulasi aktivitas
	var totalBorrows, totalVisits, totalAtts, totalSurveys int64
	db.Model(&model.Booking{}).Count(&totalBorrows)
	db.Model(&model.VisitReservation{}).Count(&totalVisits)
	db.Model(&model.Attendance{}).Count(&totalAtts)
	db.Model(&model.Survey{}).Count(&totalSurveys)
	totalActivities := int(totalBorrows + totalVisits + totalAtts + totalSurveys)

	var archive model.MonthlyArchive
	err = db.Where("period_month = ?", monthParam).First(&archive).Error
	if err == nil {
		archive.TotalActivities = totalActivities
		archive.PeriodLabel = label
		archive.ArchivedAt = now
		archive.Status = "Tersimpan"
		db.Save(&archive)
	} else {
		archive = model.MonthlyArchive{
			PeriodMonth:     monthParam,
			PeriodLabel:     label,
			TotalActivities: totalActivities,
			Status:          "Tersimpan",
			FilePath:        fmt.Sprintf("/exports/Rekap_%s.csv", monthParam),
			ArchivedAt:      now,
		}
		db.Create(&archive)
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Arsip bulanan untuk periode %s berhasil diperbarui (Total: %d aktivitas).", label, totalActivities),
		"data":    archive,
	})
}


