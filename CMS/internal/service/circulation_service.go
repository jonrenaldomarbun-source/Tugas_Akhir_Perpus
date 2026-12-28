package service

import (
	"errors"
	"fmt"
	"log"
	"net/smtp"
	"net/url"
	"os"
	"strings"
	"time"

	"CMS/config"
	"CMS/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CirculationService struct{}

func NewCirculationService() *CirculationService {
	return &CirculationService{}
}

type CreateBookingDTO struct {
	UserID        *uint  `json:"user_id,omitempty"`
	BorrowerName  string `json:"borrower_name"`
	BorrowerPhone string `json:"borrower_phone"`
	BorrowerEmail string `json:"borrower_email"`
	BookID        uint   `json:"book_id"`
	BookCode      string `json:"book_code"`
	BookTitle     string `json:"book_title"`
}

// CreateBooking mengeksekusi peminjaman buku dengan penguncian baris basis data (Row-Locking)
func (s *CirculationService) CreateBooking(dto CreateBookingDTO) (*model.Booking, error) {
	db := config.DB
	var booking model.Booking

	err := db.Transaction(func(tx *gorm.DB) error {
		var book model.Book

		// Cari buku berdasarkan BookID atau BmnCode atau Title
		query := tx
		// Tambahkan SELECT ... FOR UPDATE bila didukung database
		if config.AppConfig.DBDriver == "postgres" {
			query = query.Clauses(clause.Locking{Strength: "UPDATE"})
		}

		if dto.BookID > 0 {
			if err := query.First(&book, dto.BookID).Error; err != nil {
				return errors.New("buku tidak ditemukan")
			}
		} else if dto.BookCode != "" {
			if err := query.Where("bmn_code = ?", dto.BookCode).First(&book).Error; err != nil {
				// Coba cari berdasar DDC
				if err := query.Where("ddc_code = ?", dto.BookCode).First(&book).Error; err != nil {
					return errors.New("buku dengan kode inventaris " + dto.BookCode + " tidak ditemukan")
				}
			}
		} else if dto.BookTitle != "" {
			if err := query.Where("title LIKE ?", "%"+dto.BookTitle+"%").First(&book).Error; err != nil {
				return errors.New("buku dengan judul " + dto.BookTitle + " tidak ditemukan")
			}
		} else {
			return errors.New("informasi buku (ID, Kode, atau Judul) wajib disertakan")
		}

		// Validasi ketersediaan stok
		if book.StockAvailable <= 0 {
			return errors.New("stok buku '" + book.Title + "' saat ini tidak tersedia (sedang dipinjam)")
		}

		// Kurangkan stok buku secara atomik
		book.StockAvailable -= 1
		if book.StockAvailable < 0 {
			book.StockAvailable = 0
		}
		if book.StockAvailable > book.StockTotal {
			book.StockAvailable = book.StockTotal
		}
		if err := tx.Save(&book).Error; err != nil {
			return err
		}

		now := time.Now()
		// Aturan Seragam PRD: Tepat 21 Hari Kalender
		dueDate := now.AddDate(0, 0, 21)

		bookingCode := fmt.Sprintf("BK-%s-%03d", now.Format("20060102"), now.Unix()%1000)
		receiptNumber := fmt.Sprintf("STT-BPK-%s/%03d", now.Format("2006/01"), now.Unix()%1000)

		booking = model.Booking{
			BookingCode:   bookingCode,
			BookID:        book.ID,
			UserID:        dto.UserID,
			BorrowerName:  dto.BorrowerName,
			BorrowerPhone: dto.BorrowerPhone,
			BorrowerEmail: dto.BorrowerEmail,
			BorrowDate:    now,
			DueDate:       dueDate,
			ReceiptNumber: receiptNumber,
			Status:        "borrowed",
			Notes:         "Peminjaman standar 21 hari kalender",
			CreatedAt:     now,
			UpdatedAt:     now,
		}

		if err := tx.Create(&booking).Error; err != nil {
			return err
		}

		// Preload data buku untuk respon
		booking.Book = book
		return nil
	})

	if err != nil {
		return nil, err
	}

	if booking.Status == "returned" {
		s.createBookingNotification(
			config.DB,
			&booking,
			"returned",
			"Buku Berhasil Dikembalikan",
			fmt.Sprintf("Pengembalian buku \"%s\" (No. Resi: %s) telah dicatat oleh petugas perpustakaan. Terima kasih.", booking.Book.Title, booking.ReceiptNumber),
		)
	}

	return &booking, nil
}

// ToggleReturnStatus mengeksekusi pengembalian 1-klik secara atomik
func (s *CirculationService) ToggleReturnStatus(bookingID uint) (*model.Booking, error) {
	db := config.DB
	var booking model.Booking

	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Preload("Book").First(&booking, bookingID).Error; err != nil {
			return errors.New("data peminjaman tidak ditemukan")
		}

		var book model.Book
		if err := tx.First(&book, booking.BookID).Error; err != nil {
			return errors.New("data buku terkait tidak ditemukan")
		}

		now := time.Now()
		if booking.Status != "returned" {
			// Tandai Sudah Dikembalikan
			booking.Status = "returned"
			booking.ReturnDate = &now

			// Tambah stok ketersediaan buku +1 sesuai jumlah buku yang dikembalikan
			book.StockAvailable += 1
			// Validasi batas atas: ketersediaan tidak boleh melebihi total stok buku
			if book.StockAvailable > book.StockTotal {
				book.StockAvailable = book.StockTotal
			}
			// Validasi batas bawah: ketersediaan tidak boleh minus
			if book.StockAvailable < 0 {
				book.StockAvailable = 0
			}
			if err := tx.Save(&book).Error; err != nil {
				return err
			}
		} else {
			// Batalkan Pengembalian (Undo status ke Sedang Dipinjam / Overdue)
			booking.ReturnDate = nil
			if now.After(booking.DueDate) {
				booking.Status = "overdue"
			} else {
				booking.Status = "borrowed"
			}

			// Kurangi stok ketersediaan buku -1
			book.StockAvailable -= 1
			// Validasi batas bawah: tidak boleh minus
			if book.StockAvailable < 0 {
				book.StockAvailable = 0
			}
			// Validasi batas atas: tidak melebihi total stok
			if book.StockAvailable > book.StockTotal {
				book.StockAvailable = book.StockTotal
			}
			if err := tx.Save(&book).Error; err != nil {
				return err
			}
		}

		booking.UpdatedAt = now
		if err := tx.Save(&booking).Error; err != nil {
			return err
		}

		booking.Book = book
		return nil
	})

	if err != nil {
		return nil, err
	}

	if booking.Status == "returned" {
		s.createBookingNotification(
			config.DB,
			&booking,
			"returned",
			"Buku Berhasil Dikembalikan",
			fmt.Sprintf("Pengembalian buku \"%s\" (No. Resi: %s) telah dicatat oleh petugas perpustakaan. Terima kasih.", booking.Book.Title, booking.ReceiptNumber),
		)
	}

	return &booking, nil
}

// SendReminder menghasilkan tautan WhatsApp dan mengirim email teguran resmi
func (s *CirculationService) SendReminder(bookingID uint) (map[string]interface{}, error) {
	var booking model.Booking
	if err := config.DB.Preload("Book").First(&booking, bookingID).Error; err != nil {
		return nil, errors.New("data peminjaman tidak ditemukan")
	}

	now := time.Now()
	cleanPhone := strings.ReplaceAll(booking.BorrowerPhone, "-", "")
	cleanPhone = strings.ReplaceAll(cleanPhone, " ", "")
	cleanPhone = strings.ReplaceAll(cleanPhone, "+", "")
	if strings.HasPrefix(cleanPhone, "0") {
		cleanPhone = "62" + cleanPhone[1:]
	}

	// Hitung status sisa hari atau keterlambatan
	dueStr := booking.DueDate.Format("02 Jan 2006")
	var statusMsg string
	if now.After(booking.DueDate) {
		daysLate := int(now.Sub(booking.DueDate).Hours() / 24)
		statusMsg = fmt.Sprintf("telah melewati batas waktu peminjaman 21 hari (terlambat %d hari sejak %s)", daysLate, dueStr)
	} else {
		daysLeft := int(booking.DueDate.Sub(now).Hours() / 24)
		statusMsg = fmt.Sprintf("mendekati batas waktu peminjaman 21 hari (sisa %d hari, jatuh tempo pada %s)", daysLeft, dueStr)
	}

	waText := fmt.Sprintf(
		"Yth. Bapak/Ibu %s,\n\nKami dari Perpustakaan BPK RI Perwakilan Provinsi Lampung menginformasikan bahwa peminjaman buku:\n\n*Judul:* %s\n*Kode Buku:* %s\n*No. Resi:* %s\n\nSaat ini status peminjaman %s.\n\nMohon kesediaannya untuk mengembalikan buku fisik tersebut ke ruang perpustakaan atau menghubungi petugas sirkulasi kami.\n\nTerima kasih atas kerja samanya.\n\n_Subbagian Humas & Perpustakaan BPK RI Perwakilan Lampung_",
		booking.BorrowerName, booking.Book.Title, booking.Book.BmnCode, booking.ReceiptNumber, statusMsg,
	)

	waLink := fmt.Sprintf("https://wa.me/%s?text=%s", cleanPhone, url.QueryEscape(waText))

	// Pengiriman Email via SMTP (jika host tersedia)
	emailSent := false
	var emailErr string
	if booking.BorrowerEmail != "" {
		subject := fmt.Sprintf("Teguran Pengembalian Pustaka: %s - BPK RI Perwakilan Lampung", booking.Book.Title)
		emailSent, emailErr = sendReminderEmail(booking.BorrowerEmail, subject, waText)
	}

	// Simpan juga ke kotak masuk notifikasi APK untuk pengguna internal
	s.createBookingNotification(
		config.DB,
		&booking,
		"manual",
		fmt.Sprintf("Pengingat Pengembalian: %s", booking.Book.Title),
		waText,
	)

	// Update timestamp pengiriman pengingat di database
	booking.ReminderSentAt = &now
	_ = config.DB.Save(&booking)

	return map[string]interface{}{
		"wa_link":       waLink,
		"wa_text":       waText,
		"borrower_name": booking.BorrowerName,
		"email":         booking.BorrowerEmail,
		"email_sent":    emailSent,
		"email_error":   emailErr,
		"message":       fmt.Sprintf("Peringatan pengembalian buku untuk %s telah disiapkan.", booking.BorrowerName),
	}, nil
}

// ProcessAutoReminders memeriksa peminjaman aktif dan mengirim pengingat H-3, H-1, dan terlambat (overdue)
// via Email SMTP serta menyimpannya ke kotak masuk notifikasi APK pengguna internal.
func (s *CirculationService) ProcessAutoReminders() (map[string]interface{}, error) {
	db := config.DB
	var bookings []model.Booking
	if err := db.Preload("Book").
		Where("status IN ? AND return_date IS NULL", []string{"borrowed", "overdue"}).
		Find(&bookings).Error; err != nil {
		return nil, err
	}

	wib := time.FixedZone("WIB", 7*3600)
	now := time.Now().In(wib)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, wib)

	stats := map[string]int{
		"checked":               len(bookings),
		"sent_h3":               0,
		"sent_h1":               0,
		"sent_overdue":          0,
		"emails_sent":           0,
		"notifications_created": 0,
	}

	for i := range bookings {
		b := &bookings[i]
		dueWIB := b.DueDate.In(wib)
		dueDay := time.Date(dueWIB.Year(), dueWIB.Month(), dueWIB.Day(), 0, 0, 0, 0, wib)
		daysLeft := int(dueDay.Sub(today).Hours() / 24)

		var stage string
		if daysLeft < 0 {
			stage = "overdue"
			if b.Status == "borrowed" {
				b.Status = "overdue"
				_ = db.Model(b).Update("status", "overdue").Error
			}
		} else if daysLeft <= 1 {
			stage = "h1"
		} else if daysLeft <= 3 {
			stage = "h3"
		} else {
			continue
		}

		// Hindari duplikasi pengiriman pada tahap pengingat yang sama
		if b.LastReminderStage == stage {
			continue
		}

		subject, title, body := buildStageReminderContent(b, stage, daysLeft)

		if b.BorrowerEmail != "" {
			ok, _ := sendReminderEmail(b.BorrowerEmail, subject, body)
			if ok {
				stats["emails_sent"]++
			}
		}

		if s.createBookingNotification(db, b, stage, title, body) {
			stats["notifications_created"]++
		}

		sentAt := time.Now()
		_ = db.Model(b).Updates(map[string]interface{}{
			"reminder_sent_at":    &sentAt,
			"last_reminder_stage": stage,
		}).Error

		switch stage {
		case "h3":
			stats["sent_h3"]++
		case "h1":
			stats["sent_h1"]++
		case "overdue":
			stats["sent_overdue"]++
		}
	}

	return map[string]interface{}{
		"checked":               stats["checked"],
		"sent_h3":               stats["sent_h3"],
		"sent_h1":               stats["sent_h1"],
		"sent_overdue":          stats["sent_overdue"],
		"emails_sent":           stats["emails_sent"],
		"notifications_created": stats["notifications_created"],
		"processed_at":          now.Format(time.RFC3339),
	}, nil
}

// SyncUserBookingNotifications memastikan pengingat H-3/H-1/overdue untuk peminjaman aktif
// milik pengguna sudah masuk ke tabel notifications (berguna di mode lokal maupun sebelum cron berjalan).
func (s *CirculationService) SyncUserBookingNotifications(userID uint, userEmail string) {
	db := config.DB
	var bookings []model.Booking
	query := db.Preload("Book").Where("status IN ? AND return_date IS NULL", []string{"borrowed", "overdue"})
	if userID > 0 && strings.TrimSpace(userEmail) != "" {
		query = query.Where("user_id = ? OR LOWER(borrower_email) = LOWER(?)", userID, strings.TrimSpace(userEmail))
	} else if userID > 0 {
		query = query.Where("user_id = ?", userID)
	} else if strings.TrimSpace(userEmail) != "" {
		query = query.Where("LOWER(borrower_email) = LOWER(?)", strings.TrimSpace(userEmail))
	} else {
		return
	}

	if err := query.Find(&bookings).Error; err != nil {
		return
	}

	wib := time.FixedZone("WIB", 7*3600)
	now := time.Now().In(wib)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, wib)

	for i := range bookings {
		b := &bookings[i]
		dueWIB := b.DueDate.In(wib)
		dueDay := time.Date(dueWIB.Year(), dueWIB.Month(), dueWIB.Day(), 0, 0, 0, 0, wib)
		daysLeft := int(dueDay.Sub(today).Hours() / 24)

		var stage string
		if daysLeft < 0 {
			stage = "overdue"
			if b.Status == "borrowed" {
				b.Status = "overdue"
				_ = db.Model(b).Update("status", "overdue").Error
			}
		} else if daysLeft <= 1 {
			stage = "h1"
		} else if daysLeft <= 3 {
			stage = "h3"
		} else {
			continue
		}

		_, title, body := buildStageReminderContent(b, stage, daysLeft)
		targetUID := userID
		if targetUID == 0 && b.UserID != nil {
			targetUID = *b.UserID
		}
		if targetUID > 0 {
			var existingCount int64
			db.Model(&model.Notification{}).
				Where("user_id = ? AND booking_id = ? AND reminder_stage = ?", targetUID, b.ID, stage).
				Count(&existingCount)
			if existingCount == 0 {
				_ = db.Create(&model.Notification{
					UserID:        targetUID,
					BookingID:     &b.ID,
					ReminderStage: stage,
					Title:         title,
					Message:       body,
					IsRead:        false,
				}).Error
			}
		}
	}
}

func buildStageReminderContent(b *model.Booking, stage string, daysLeft int) (string, string, string) {
	dueStr := b.DueDate.Format("02 Jan 2006")
	var subject, title, statusLine string

	switch stage {
	case "h3":
		subject = fmt.Sprintf("[Pengingat H-%d] Pengembalian Buku: %s - BPK RI Lampung", daysLeft, b.Book.Title)
		title = fmt.Sprintf("Pengingat H-%d: Jatuh Tempo %s", daysLeft, dueStr)
		statusLine = fmt.Sprintf("masa peminjaman tinggal %d hari lagi (jatuh tempo pada %s)", daysLeft, dueStr)
	case "h1":
		if daysLeft <= 0 {
			subject = fmt.Sprintf("[Jatuh Tempo Hari Ini] Pengembalian Buku: %s - BPK RI Lampung", b.Book.Title)
			title = "Jatuh Tempo Hari Ini"
			statusLine = fmt.Sprintf("jatuh tempo pengembalian adalah hari ini (%s)", dueStr)
		} else {
			subject = fmt.Sprintf("[Pengingat H-1] Pengembalian Buku Besok: %s - BPK RI Lampung", b.Book.Title)
			title = fmt.Sprintf("Pengingat H-1: Jatuh Tempo Besok (%s)", dueStr)
			statusLine = fmt.Sprintf("masa peminjaman berakhir besok (sisa 1 hari, jatuh tempo pada %s)", dueStr)
		}
	default:
		daysLate := -daysLeft
		subject = fmt.Sprintf("[Terlambat %d Hari] Anda Melewati Masa Peminjaman: %s", daysLate, b.Book.Title)
		title = fmt.Sprintf("Melewati Masa Peminjaman (%d Hari)", daysLate)
		statusLine = fmt.Sprintf("Anda sudah melewati masa peminjaman 21 hari (terlambat %d hari sejak %s)", daysLate, dueStr)
	}

	body := fmt.Sprintf(
		"Yth. Bapak/Ibu %s,\n\nKami dari Perpustakaan BPK RI Perwakilan Provinsi Lampung menginformasikan bahwa peminjaman buku:\n\nJudul: %s\nKode Buku: %s\nNo. Resi: %s\n\nSaat ini %s.\n\nMohon kesediaannya untuk segera mengembalikan buku fisik tersebut ke ruang perpustakaan atau menghubungi petugas sirkulasi kami.\n\nTerima kasih atas kerja samanya.\n\nSubbagian Humas & Perpustakaan BPK RI Perwakilan Lampung",
		b.BorrowerName, b.Book.Title, b.Book.BmnCode, b.ReceiptNumber, statusLine,
	)
	return subject, title, body
}

func sendReminderEmail(toEmail, subject, body string) (bool, string) {
	smtpHost := os.Getenv("SMTP_HOST")
	smtpPort := os.Getenv("SMTP_PORT")
	smtpUser := os.Getenv("SMTP_USER")
	smtpPass := os.Getenv("SMTP_PASSWORD")

	if smtpHost != "" && smtpPass != "app_password_here" && smtpPass != "" {
		auth := smtp.PlainAuth("", smtpUser, smtpPass, smtpHost)
		to := []string{toEmail}
		msg := []byte(fmt.Sprintf(
			"From: %s\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
			smtpUser, toEmail, subject, body,
		))
		if err := smtp.SendMail(smtpHost+":"+smtpPort, auth, smtpUser, to, msg); err != nil {
			log.Printf("[SMTP] Gagal mengirim email ke %s: %v", toEmail, err)
			return false, err.Error()
		}
		log.Printf("[SMTP] Email pengingat berhasil dikirim ke %s", toEmail)
		return true, ""
	}

	log.Printf("[Notification Simulation] Email pengingat disiapkan untuk: %s (%s)", toEmail, subject)
	return true, ""
}

func (s *CirculationService) createBookingNotification(db *gorm.DB, b *model.Booking, stage, title, message string) bool {
	userID := b.UserID
	if userID == nil && strings.TrimSpace(b.BorrowerEmail) != "" {
		var u model.User
		if err := db.Select("id").Where("LOWER(email) = LOWER(?)", strings.TrimSpace(b.BorrowerEmail)).First(&u).Error; err == nil {
			userID = &u.ID
		}
	}
	if userID == nil {
		return false
	}

	var existingCount int64
	db.Model(&model.Notification{}).
		Where("user_id = ? AND booking_id = ? AND reminder_stage = ?", *userID, b.ID, stage).
		Count(&existingCount)
	if existingCount > 0 && stage != "manual" && stage != "returned" {
		return false
	}

	notif := model.Notification{
		UserID:        *userID,
		BookingID:     &b.ID,
		ReminderStage: stage,
		Title:         title,
		Message:       message,
		IsRead:        false,
	}
	if err := db.Create(&notif).Error; err != nil {
		log.Printf("[Notification] Gagal menyimpan notifikasi user %d: %v", *userID, err)
		return false
	}
	return true
}

// GenerateReceiptHTML membuat dokumen Surat Tanda Terima Peminjaman resmi berformat cetak A4
func (s *CirculationService) GenerateReceiptHTML(booking *model.Booking) string {
	borrowDateStr := booking.BorrowDate.Format("02 January 2006")
	dueDateStr := booking.DueDate.Format("02 January 2006")
	returnDateStr := "Belum dikembalikan"
	if booking.ReturnDate != nil {
		returnDateStr = booking.ReturnDate.Format("02 January 2006, 15:04 WIB")
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="utf-8">
  <title>Surat Tanda Terima Peminjaman • %s</title>
  <style>
    @page { size: A4 portrait; margin: 15mm; }
    body { font-family: 'Times New Roman', serif; color: #111; line-height: 1; margin: 0; padding: 12px; }
    .header { text-align: center; border-bottom: 3px double #000; padding-bottom: 8px; margin-bottom: 14px; }
    .header h2 { font-size: 15pt; margin: 0; text-transform: uppercase; font-weight: bold; }
    .header h3 { font-size: 13pt; margin: 3px 0; font-weight: bold; }
    .header p { font-size: 9.5pt; margin: 2px 0; font-style: italic; }
    .title-box { text-align: center; margin-bottom: 14px; }
    .title-box h4 { font-size: 12.5pt; text-decoration: underline; margin: 0 0 4px 0; text-transform: uppercase; }
    .title-box span { font-size: 10pt; font-family: monospace; }
    .content-table { width: 100%%; border-collapse: collapse; margin-bottom: 14px; font-size: 10.5pt; }
    .content-table td { padding: 4px 4px; vertical-align: top; }
    .content-table td.label { width: 32%%; font-weight: bold; }
    .content-table td.colon { width: 3%%; text-align: center; }
    .rule-box { border: 1px solid #777; background: #fdfdfd; padding: 8px 10px; font-size: 9pt; margin-bottom: 16px; line-height: 1.15; }
    .sign-table { width: 100%%; margin-top: 18px; font-size: 10.5pt; page-break-inside: avoid; }
    .sign-table td { width: 50%%; text-align: center; vertical-align: top; }
    .stamp-badge { display: inline-block; border: 2px solid #800000; color: #800000; padding: 3px 10px; font-weight: bold; text-transform: uppercase; border-radius: 4px; font-size: 8.5pt; margin-top: 6px; margin-bottom: 4px; }
    @media print {
      body { padding: 0; }
      .no-print { display: none; }
    }
  </style>
</head>
<body>
  <div class="no-print" style="margin-bottom: 20px; text-align: right;">
    <button onclick="window.print()" style="padding: 8px 18px; background: #800000; color: #fff; font-weight: bold; border: none; border-radius: 6px; cursor: pointer;">
      🖨️ Cetak Formulir A4
    </button>
  </div>

  <div class="header">
    <h2>BADAN PEMERIKSA KEUANGAN REPUBLIK INDONESIA</h2>
    <h3>PERWAKILAN PROVINSI LAMPUNG</h3>
    <p>Jl. Pangeran Emir M. Noer No. 11 B, Telukbetung Utara, Bandar Lampung — Telepon: (0721) 486801</p>
    <p>Sistem Informasi Kepustakaan Digital LION (Library On haNd)</p>
  </div>

  <div class="title-box">
    <h4>SURAT TANDA TERIMA PEMINJAMAN PUSTAKA</h4>
    <span>Nomor Resi: %s</span>
  </div>

  <table class="content-table">
    <tr>
      <td class="label">Nama Pemustaka</td>
      <td class="colon">:</td>
      <td><strong>%s</strong></td>
    </tr>
    <tr>
      <td class="label">No. Kontak / WhatsApp</td>
      <td class="colon">:</td>
      <td>%s</td>
    </tr>
    <tr>
      <td class="label">Alamat Surat Elektronik (Email)</td>
      <td class="colon">:</td>
      <td>%s</td>
    </tr>
    <tr>
      <td class="label">Kode Inventaris BMN / DDC</td>
      <td class="colon">:</td>
      <td>%s (Call Number: %s)</td>
    </tr>
    <tr>
      <td class="label">Judul Buku yang Dipinjam</td>
      <td class="colon">:</td>
      <td><strong>%s</strong></td>
    </tr>
    <tr>
      <td class="label">Pengarang / Penulis</td>
      <td class="colon">:</td>
      <td>%s</td>
    </tr>
    <tr>
      <td class="label">Tanggal Peminjaman</td>
      <td class="colon">:</td>
      <td>%s</td>
    </tr>
    <tr>
      <td class="label">Batas Waktu Pengembalian (21 Hari)</td>
      <td class="colon">:</td>
      <td><span style="color: #800000; font-weight: bold;">%s</span></td>
    </tr>
    <tr>
      <td class="label">Status Sirkulasi Saat Ini</td>
      <td class="colon">:</td>
      <td>%s (Status Kembali: %s)</td>
    </tr>
  </table>

  <div class="rule-box">
    <strong>Ketentuan dan Aturan Peminjaman:</strong>
    <ol style="margin: 4px 0 0 16px; padding: 0;">
      <li>Masa peminjaman pustaka berlaku tepat <strong>21 (dua puluh satu) hari kalender</strong> sejak tanggal pinjam diterbitkan.</li>
      <li>Pemustaka wajib merawat bahan pustaka dengan baik dan tidak diperkenankan merusak, mencoret, atau melipat halaman buku.</li>
      <li>Apabila masa pinjam telah habis, pemustaka wajib mengembalikan fisik buku ke ruang perpustakaan BPK RI Perwakilan Provinsi Lampung.</li>
    </ol>
  </div>

  <table class="sign-table">
    <tr>
      <td>
        Peminjam / Pemustaka,<br><br><br>
        <strong>(%s)</strong>
      </td>
      <td>
        Bandar Lampung, %s<br>
        Petugas Pustakawan BPK RI,<br><br>
        <span class="stamp-badge">TERVERIFIKASI SISTEM LION</span><br>
        <strong>(Anton Sujarwo, S.Sos.)</strong><br>
        <small>NIP. 19880412 201101 1 003</small>
      </td>
    </tr>
  </table>
</body>
</html>`,
		booking.ReceiptNumber,
		booking.ReceiptNumber,
		booking.BorrowerName,
		booking.BorrowerPhone,
		booking.BorrowerEmail,
		booking.Book.BmnCode,
		booking.Book.DdcCode,
		booking.Book.Title,
		booking.Book.Author,
		borrowDateStr,
		dueDateStr,
		booking.Status,
		returnDateStr,
		booking.BorrowerName,
		time.Now().Format("02 January 2006"),
	)
}

