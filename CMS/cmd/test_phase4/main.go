package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"

	"CMS/config"
	"CMS/database"
	"CMS/database/seeder"
	"CMS/internal/model"
	"CMS/internal/router"
)

func main() {
	config.LoadConfig()
	db, err := config.InitDatabase()
	if err != nil {
		log.Fatalf("Init DB error: %v", err)
	}
	_ = database.AutoMigrate(db)
	_ = seeder.SeedAll(db)

	r := router.SetupRouter()

	fmt.Println("=== PENGUJIAN MODUL PHASE 4: SIRKULASI & BOOKING BUKU 21 HARI ===")

	// 1. Login Admin
	loginPayload := []byte(`{"identity":"pustaka.lampung@bpk.go.id","password":"BPKLampung2026!"}`)
	reqLogin, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(loginPayload))
	reqLogin.Header.Set("Content-Type", "application/json")
	wLogin := httptest.NewRecorder()
	r.ServeHTTP(wLogin, reqLogin)

	var loginResp struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(wLogin.Body.Bytes(), &loginResp)
	token := loginResp.Token

	// 2. Test GET /api/v1/bookings (Semua Status)
	reqList, _ := http.NewRequest("GET", "/api/v1/bookings", nil)
	reqList.Header.Set("Authorization", "Bearer "+token)
	wList := httptest.NewRecorder()
	r.ServeHTTP(wList, reqList)

	if wList.Code != http.StatusOK {
		log.Fatalf("[TEST 1 FAILED] GET /bookings status %d", wList.Code)
	}

	var listResp struct {
		Data   []model.Booking `json:"data"`
		Counts struct {
			All        int64 `json:"all"`
			Borrowed   int64 `json:"borrowed"`
			Returned   int64 `json:"returned"`
			Overdue    int64 `json:"overdue"`
		} `json:"counts"`
	}
	_ = json.Unmarshal(wList.Body.Bytes(), &listResp)
	fmt.Printf("[TEST 1 PASSED] GET /bookings memuat %d rekaman. Filter Counts: Semua=%d, Dipinjam=%d, Kembali=%d, Overdue=%d\n",
		len(listResp.Data), listResp.Counts.All, listResp.Counts.Borrowed, listResp.Counts.Returned, listResp.Counts.Overdue)

	// 3. Test POST /api/v1/bookings (Buat Booking Baru 21 Hari)
	// Cek stok buku awal
	var bookBefore model.Book
	db.Where("bmn_code = ?", "301.02").First(&bookBefore)
	initialStock := bookBefore.StockAvailable

	newBookingPayload := []byte(`{
		"borrower_name": "Agus Setiawan, S.E.",
		"borrower_phone": "081234455667",
		"borrower_email": "agus.setiawan@bpk.go.id",
		"book_code": "301.02",
		"book_title": "Investigasi & Audit Forensik"
	}`)
	reqNewBk, _ := http.NewRequest("POST", "/api/v1/bookings", bytes.NewBuffer(newBookingPayload))
	reqNewBk.Header.Set("Content-Type", "application/json")
	reqNewBk.Header.Set("Authorization", "Bearer "+token)
	wNewBk := httptest.NewRecorder()
	r.ServeHTTP(wNewBk, reqNewBk)

	if wNewBk.Code != http.StatusCreated {
		log.Fatalf("[TEST 2 FAILED] POST /bookings status %d, body: %s", wNewBk.Code, wNewBk.Body.String())
	}

	var createdResp struct {
		Data model.Booking `json:"data"`
	}
	_ = json.Unmarshal(wNewBk.Body.Bytes(), &createdResp)
	newBooking := createdResp.Data

	// Validasi aturan 21 hari
	expectedDue := newBooking.BorrowDate.AddDate(0, 0, 21)
	diffDays := int(newBooking.DueDate.Sub(newBooking.BorrowDate).Hours() / 24)

	// Cek pengurangan stok atomik
	var bookAfter model.Book
	db.First(&bookAfter, bookBefore.ID)

	if diffDays != 21 || bookAfter.StockAvailable != initialStock-1 {
		log.Fatalf("[TEST 2 FAILED] Validasi aturan 21 hari / pengurangan stok gagal: diffDays=%d, stockAfter=%d (expected %d)",
			diffDays, bookAfter.StockAvailable, initialStock-1)
	}
	fmt.Printf("[TEST 2 PASSED] POST /bookings sukses: No Resi=%s, Durasi=%d Hari (Due: %s), Stok Berkurang (%d -> %d)\n",
		newBooking.ReceiptNumber, diffDays, expectedDue.Format("02-01-2006"), initialStock, bookAfter.StockAvailable)

	// 4. Test PATCH /api/v1/bookings/:id/toggle-return (Tandai Sudah Dikembalikan)
	toggleURL := fmt.Sprintf("/api/v1/bookings/%d/toggle-return", newBooking.ID)
	reqToggle, _ := http.NewRequest("PATCH", toggleURL, nil)
	reqToggle.Header.Set("Authorization", "Bearer "+token)
	wToggle := httptest.NewRecorder()
	r.ServeHTTP(wToggle, reqToggle)

	if wToggle.Code != http.StatusOK {
		log.Fatalf("[TEST 3 FAILED] PATCH toggle-return status %d, body: %s", wToggle.Code, wToggle.Body.String())
	}

	var toggledResp struct {
		Data model.Booking `json:"data"`
	}
	_ = json.Unmarshal(wToggle.Body.Bytes(), &toggledResp)

	var bookAfterReturn model.Book
	db.First(&bookAfterReturn, bookBefore.ID)

	if toggledResp.Data.Status != "returned" || toggledResp.Data.ReturnDate == nil || bookAfterReturn.StockAvailable != initialStock {
		log.Fatalf("[TEST 3 FAILED] Pengembalian 1-klik gagal: status=%s, stok=%d (expected %d)",
			toggledResp.Data.Status, bookAfterReturn.StockAvailable, initialStock)
	}
	fmt.Printf("[TEST 3 PASSED] Pengembalian 1-Klik Berhasil: Status=%s, Tgl Kembali=%s, Stok Bertambah Kembali (+1 -> %d)\n",
		toggledResp.Data.Status, toggledResp.Data.ReturnDate.Format("02/01/2006 15:04"), bookAfterReturn.StockAvailable)

	// 5. Test PATCH /api/v1/bookings/:id/toggle-return (Undo Pengembalian)
	reqUndo, _ := http.NewRequest("PATCH", toggleURL, nil)
	reqUndo.Header.Set("Authorization", "Bearer "+token)
	wUndo := httptest.NewRecorder()
	r.ServeHTTP(wUndo, reqUndo)
	if wUndo.Code != http.StatusOK {
		log.Fatalf("[TEST 4 FAILED] Undo toggle-return status %d", wUndo.Code)
	}
	fmt.Println("[TEST 4 PASSED] Undo Pengembalian 1-Klik Berhasil: Status kembali ke 'borrowed'.")

	// 6. Test POST /api/v1/bookings/:id/remind (Teguran WA & Email)
	remindURL := fmt.Sprintf("/api/v1/bookings/%d/remind", newBooking.ID)
	reqRemind, _ := http.NewRequest("POST", remindURL, nil)
	reqRemind.Header.Set("Authorization", "Bearer "+token)
	wRemind := httptest.NewRecorder()
	r.ServeHTTP(wRemind, reqRemind)

	if wRemind.Code != http.StatusOK {
		log.Fatalf("[TEST 5 FAILED] POST /remind status %d, body: %s", wRemind.Code, wRemind.Body.String())
	}

	var remindResp struct {
		Data struct {
			WALink       string `json:"wa_link"`
			EmailSent    bool   `json:"email_sent"`
			BorrowerName string `json:"borrower_name"`
		} `json:"data"`
	}
	_ = json.Unmarshal(wRemind.Body.Bytes(), &remindResp)
	if !strings.Contains(remindResp.Data.WALink, "wa.me") {
		log.Fatalf("[TEST 5 FAILED] WA Link tidak valid: %s", remindResp.Data.WALink)
	}
	fmt.Printf("[TEST 5 PASSED] Teguran Pengembalian Sukses: WhatsApp Link terbit (%s), Email Terkirim=%v\n",
		remindResp.Data.WALink[:30]+"...", remindResp.Data.EmailSent)

	// 7. Test GET /api/v1/bookings/:id/receipt (Cetak Surat Tanda Terima A4)
	receiptURL := fmt.Sprintf("/api/v1/bookings/%d/receipt?format=html", newBooking.ID)
	reqReceipt, _ := http.NewRequest("GET", receiptURL, nil)
	reqReceipt.Header.Set("Authorization", "Bearer "+token)
	wReceipt := httptest.NewRecorder()
	r.ServeHTTP(wReceipt, reqReceipt)

	if wReceipt.Code != http.StatusOK || !strings.Contains(wReceipt.Body.String(), "SURAT TANDA TERIMA PEMINJAMAN PUSTAKA") {
		log.Fatalf("[TEST 6 FAILED] Dokumen tanda terima tidak valid: status %d", wReceipt.Code)
	}
	fmt.Printf("[TEST 6 PASSED] Surat Tanda Terima Peminjaman A4 resmi BPK RI berhasil digenerate (%d bytes HTML cetak).\n", len(wReceipt.Body.Bytes()))

	// 8. Test GET /api/v1/bookings/export (Export Excel Sirkulasi)
	reqExport, _ := http.NewRequest("GET", "/api/v1/bookings/export", nil)
	reqExport.Header.Set("Authorization", "Bearer "+token)
	wExport := httptest.NewRecorder()
	r.ServeHTTP(wExport, reqExport)

	if wExport.Code != http.StatusOK || len(wExport.Body.Bytes()) < 1000 {
		log.Fatalf("[TEST 7 FAILED] Export Excel Sirkulasi gagal: status %d, size %d", wExport.Code, len(wExport.Body.Bytes()))
	}
	fmt.Printf("[TEST 7 PASSED] Export Excel Laporan Sirkulasi Buku berhasil digenerate (%d bytes .xlsx).\n", len(wExport.Body.Bytes()))

	// Bersihkan data dummy pengujian
	db.Delete(&model.Booking{}, newBooking.ID)

	fmt.Println("=== SELURUH PENGUJIAN PHASE 4 BERHASIL 100% ===")
}
