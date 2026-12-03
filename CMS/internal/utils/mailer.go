package utils

import (
	"fmt"
	"log"
	"net/smtp"
	"strings"

	"CMS/config"
)

// SendVerificationEmail mengirim tautan verifikasi email ke pengguna
func SendVerificationEmail(toEmail, fullName, verifyURL string) error {
	subject := "Verifikasi Email Akun LION Perpustakaan BPK"
	body := fmt.Sprintf(
		"Halo %s,\r\n\r\n"+
			"Terima kasih telah mendaftar di Portal LION Perpustakaan BPK RI Perwakilan Provinsi Lampung.\r\n"+
			"Silakan verifikasi alamat email Anda dengan membuka tautan berikut:\r\n\r\n"+
			"%s\r\n\r\n"+
			"Tautan ini berlaku selama %d menit.\r\n"+
			"Jika Anda tidak merasa mendaftar, abaikan email ini.\r\n",
		fullName, verifyURL, int(config.AppConfig.EmailVerificationTTL.Minutes()),
	)
	return sendEmail(toEmail, subject, body)
}

// SendPasswordResetEmail mengirim tautan reset password ke pengguna
func SendPasswordResetEmail(toEmail, fullName, resetURL string) error {
	subject := "Permintaan Reset Password - LION Perpustakaan BPK"
	body := fmt.Sprintf(
		"Halo %s,\r\n\r\n"+
			"Kami menerima permintaan untuk mengatur ulang kata sandi akun Anda.\r\n"+
			"Gunakan tautan atau token berikut untuk membuat kata sandi baru:\r\n\r\n"+
			"%s\r\n\r\n"+
			"Tautan ini berlaku selama %d menit.\r\n"+
			"Jika Anda tidak meminta reset password, abaikan email ini.\r\n",
		fullName, resetURL, int(config.AppConfig.PasswordResetTTL.Minutes()),
	)
	return sendEmail(toEmail, subject, body)
}

// SendBiometricAlertEmail mengirim notifikasi peringatan jika terjadi percobaan login wajah gagal berulang
func SendBiometricAlertEmail(toEmail, fullName, reason string) error {
	subject := "Peringatan Keamanan Biometrik - LION Perpustakaan BPK"
	body := fmt.Sprintf(
		"Halo %s,\r\n\r\n"+
			"Sistem mendeteksi percobaan login wajah gagal berulang pada akun Anda (%s).\r\n"+
			"Untuk keamanan, fitur login wajah dikunci sementara dan Anda tetap dapat login menggunakan email + password.\r\n\r\n"+
			"Jika bukan Anda yang melakukannya, segera ganti password akun Anda.\r\n",
		fullName, reason,
	)
	return sendEmail(toEmail, subject, body)
}

// IsMailerDevMode bernilai true jika kredensial SMTP asli belum dikonfigurasi
func IsMailerDevMode() bool {
	cfg := config.AppConfig
	return cfg.SMTPUser == "" || cfg.SMTPPassword == "" || cfg.SMTPPassword == "app_password_here"
}

func sendEmail(to, subject, body string) error {
	cfg := config.AppConfig

	// Pada mode development tanpa kredensial SMTP asli, cetak email ke log agar mudah diuji
	if IsMailerDevMode() {
		log.Printf("[Mailer-DEV] Kepada: %s | Subjek: %s\n%s", to, subject, body)
		return nil
	}

	addr := fmt.Sprintf("%s:%d", cfg.SMTPHost, cfg.SMTPPort)
	smtpPass := strings.ReplaceAll(cfg.SMTPPassword, " ", "")
	auth := smtp.PlainAuth("", cfg.SMTPUser, smtpPass, cfg.SMTPHost)

	msg := []byte(fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=\"utf-8\"\r\n\r\n%s",
		cfg.SMTPFrom, to, subject, body,
	))

	if err := smtp.SendMail(addr, auth, cfg.SMTPUser, []string{to}, msg); err != nil {
		log.Printf("[Mailer] Gagal mengirim email ke %s: %v", to, err)
		return err
	}
	return nil
}

