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
		smtpHost := os.Getenv("SMTP_HOST")
		smtpPort := os.Getenv("SMTP_PORT")
		smtpUser := os.Getenv("SMTP_USER")
		smtpPass := os.Getenv("SMTP_PASSWORD")

		if smtpHost != "" && smtpPass != "app_password_here" && smtpPass != "" {
			auth := smtp.PlainAuth("", smtpUser, smtpPass, smtpHost)
			to := []string{booking.BorrowerEmail}
			subject := fmt.Sprintf("Teguran Pengembalian Pustaka: %s - BPK RI Perwakilan Lampung", booking.Book.Title)
			msg := []byte(fmt.Sprintf(
				"From: %s\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
				smtpUser, booking.BorrowerEmail, subject, waText,
			))
			err := smtp.SendMail(smtpHost+":"+smtpPort, auth, smtpUser, to, msg)
			if err != nil {
				emailErr = err.Error()
				log.Printf("[SMTP] Gagal mengirim email ke %s: %v", booking.BorrowerEmail, err)
			} else {
				emailSent = true
				log.Printf("[SMTP] Email teguran resmi berhasil dikirim ke %s", booking.BorrowerEmail)
			}
		} else {
			// Simulasi pengiriman di mode lokal
			emailSent = true
			log.Printf("[Notification Simulation] Email teguran disiapkan untuk: %s", booking.BorrowerEmail)
		}
	}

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
    @page { size: A4 portrait; margin: 20mm; }
    body { font-family: 'Times New Roman', serif; color: #111; line-height: 1.5; margin: 0; padding: 20px; }
    .header { text-align: center; border-bottom: 3px double #000; padding-bottom: 12px; margin-bottom: 24px; }
    .header h2 { font-size: 16pt; margin: 0; text-transform: uppercase; font-weight: bold; }
    .header h3 { font-size: 14pt; margin: 4px 0; font-weight: bold; }
    .header p { font-size: 10pt; margin: 2px 0; font-style: italic; }
    .title-box { text-align: center; margin-bottom: 24px; }
    .title-box h4 { font-size: 13pt; text-decoration: underline; margin: 0; text-transform: uppercase; }
    .title-box span { font-size: 10pt; font-family: monospace; }
    .content-table { width: 100%%; border-collapse: collapse; margin-bottom: 24px; font-size: 11pt; }
    .content-table td { padding: 6px 4px; vertical-align: top; }
    .content-table td.label { width: 32%%; font-weight: bold; }
    .content-table td.colon { width: 3%%; text-align: center; }
    .rule-box { border: 1px solid #777; background: #fdfdfd; padding: 12px; font-size: 9.5pt; margin-bottom: 30px; }
    .sign-table { width: 100%%; margin-top: 40px; font-size: 11pt; }
    .sign-table td { width: 50%%; text-align: center; vertical-align: top; }
    .stamp-badge { display: inline-block; border: 2px solid #800000; color: #800000; padding: 4px 12px; font-weight: bold; text-transform: uppercase; border-radius: 4px; font-size: 9pt; margin-top: 8px; }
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
        Peminjam / Pemustaka,<br><br><br><br><br>
        <strong>(%s)</strong>
      </td>
      <td>
        Bandar Lampung, %s<br>
        Petugas Pustakawan BPK RI,<br><br><br><br>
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

