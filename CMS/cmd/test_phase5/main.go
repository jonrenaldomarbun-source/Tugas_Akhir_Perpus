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

	fmt.Println("=== PENGUJIAN MODUL PHASE 5: JADWAL KUNJUNGAN & MASTER KATALOG ===")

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

	// 2. Test GET /api/v1/visits
	reqVisits, _ := http.NewRequest("GET", "/api/v1/visits", nil)
	reqVisits.Header.Set("Authorization", "Bearer "+token)
	wVisits := httptest.NewRecorder()
	r.ServeHTTP(wVisits, reqVisits)

	if wVisits.Code != http.StatusOK {
		log.Fatalf("[TEST 1 FAILED] GET /visits status %d", wVisits.Code)
	}
	var visitListResp struct {
		Data []model.VisitReservation `json:"data"`
	}
	_ = json.Unmarshal(wVisits.Body.Bytes(), &visitListResp)
	fmt.Printf("[TEST 1 PASSED] GET /visits berhasil memuat %d agenda kunjungan kedinasan.\n", len(visitListResp.Data))

	// 3. Test PRD Critical Requirement: Validasi Wajib Surat Kunjungan Sebelum Konfirmasi
	// Buat kunjungan TANPA surat
	noLetterVisit := model.VisitReservation{
		InstitutionName: "Dinas Pendidikan Kab. Pesawaran",
		PersonInCharge:  "Drs. Hendri, M.Pd.",
		Phone:           "081277889900",
		Purpose:         "Studi Referensi Akuntansi",
		VisitDate:       visitListResp.Data[0].VisitDate,
		Status:          "pending",
		VisitLetterPath: "", // Kosong!
	}
	db.Create(&noLetterVisit)

	// Coba konfirmasi kunjungan tanpa surat -> Harus Ditolak HTTP 403 Forbidden
	confirmNoLetterURL := fmt.Sprintf("/api/v1/visits/%d/confirm", noLetterVisit.ID)
	reqConfirmNoLetter, _ := http.NewRequest("PATCH", confirmNoLetterURL, nil)
	reqConfirmNoLetter.Header.Set("Authorization", "Bearer "+token)
	wConfirmNoLetter := httptest.NewRecorder()
	r.ServeHTTP(wConfirmNoLetter, reqConfirmNoLetter)

	if wConfirmNoLetter.Code == http.StatusForbidden && strings.Contains(wConfirmNoLetter.Body.String(), "Surat Kunjungan Kedinasan belum diunggah") {
		fmt.Println("[TEST 2 PASSED] PRD Rule Terpenuhi: Konfirmasi otomatis ditolak karena surat kunjungan belum diunggah (HTTP 403).")
	} else {
		log.Fatalf("[TEST 2 FAILED] Validasi surat kunjungan gagal diblokir: code %d, body: %s", wConfirmNoLetter.Code, wConfirmNoLetter.Body.String())
	}

	// 4. Test Konfirmasi Kunjungan DENGAN Surat Kunjungan (FEB Unila yang pending)
	var pendingVisit model.VisitReservation
	db.Where("status = ? AND visit_letter_path != ''", "pending").First(&pendingVisit)

	confirmURL := fmt.Sprintf("/api/v1/visits/%d/confirm", pendingVisit.ID)
	reqConfirm, _ := http.NewRequest("PATCH", confirmURL, nil)
	reqConfirm.Header.Set("Authorization", "Bearer "+token)
	wConfirm := httptest.NewRecorder()
	r.ServeHTTP(wConfirm, reqConfirm)

	if wConfirm.Code != http.StatusOK {
		log.Fatalf("[TEST 3 FAILED] Konfirmasi kunjungan valid gagal: status %d, body: %s", wConfirm.Code, wConfirm.Body.String())
	}
	var confirmResp struct {
		WALink string `json:"wa_link"`
	}
	_ = json.Unmarshal(wConfirm.Body.Bytes(), &confirmResp)
	fmt.Printf("[TEST 3 PASSED] Konfirmasi kunjungan berhasil disetujui (WhatsApp Link Terbit: %s)\n", confirmResp.WALink[:35]+"...")

	// 5. Test Export Excel Jadwal Kunjungan
	reqVisitExport, _ := http.NewRequest("GET", "/api/v1/visits/export", nil)
	reqVisitExport.Header.Set("Authorization", "Bearer "+token)
	wVisitExport := httptest.NewRecorder()
	r.ServeHTTP(wVisitExport, reqVisitExport)
	if wVisitExport.Code != http.StatusOK || len(wVisitExport.Body.Bytes()) < 1000 {
		log.Fatalf("[TEST 4 FAILED] Export Excel Kunjungan gagal: status %d", wVisitExport.Code)
	}
	fmt.Printf("[TEST 4 PASSED] Export Excel Jadwal Kunjungan berhasil digenerate (%d bytes .xlsx)\n", len(wVisitExport.Body.Bytes()))

	// 6. Test GET /api/v1/books & Filter Kategori
	reqBooksKeu, _ := http.NewRequest("GET", "/api/v1/books?category=Keuangan", nil)
	reqBooksKeu.Header.Set("Authorization", "Bearer "+token)
	wBooksKeu := httptest.NewRecorder()
	r.ServeHTTP(wBooksKeu, reqBooksKeu)

	if wBooksKeu.Code != http.StatusOK {
		log.Fatalf("[TEST 5 FAILED] GET /books?category=Keuangan status %d", wBooksKeu.Code)
	}
	var bookListResp struct {
		Data   []model.Book `json:"data"`
		Counts struct {
			All      int64 `json:"all"`
			Keuangan int64 `json:"keuangan"`
		} `json:"counts"`
	}
	_ = json.Unmarshal(wBooksKeu.Body.Bytes(), &bookListResp)
	fmt.Printf("[TEST 5 PASSED] GET /books?category=Keuangan memuat %d buku Keuangan (Total Semua: %d)\n",
		len(bookListResp.Data), bookListResp.Counts.All)

	// 7. Test PUT /api/v1/books/:id (Edit Metadata Buku)
	var firstBook model.Book
	db.First(&firstBook)

	updatePayload := []byte(`{
		"title": "Investigasi & Audit Forensik Keuangan Negara (Edisi Revisi)",
		"author": "Prof. Dr. Suwardi, M.Acc., CFrA.",
		"category_name": "Keuangan",
		"ddc_code": "657.45 SUW i-rev"
	}`)
	updateURL := fmt.Sprintf("/api/v1/books/%d", firstBook.ID)
	reqUpdate, _ := http.NewRequest("PUT", updateURL, bytes.NewBuffer(updatePayload))
	reqUpdate.Header.Set("Content-Type", "application/json")
	reqUpdate.Header.Set("Authorization", "Bearer "+token)
	wUpdate := httptest.NewRecorder()
	r.ServeHTTP(wUpdate, reqUpdate)

	if wUpdate.Code != http.StatusOK {
		log.Fatalf("[TEST 6 FAILED] PUT /books/:id gagal: status %d, body: %s", wUpdate.Code, wUpdate.Body.String())
	}
	fmt.Println("[TEST 6 PASSED] Edit Metadata Buku Fisik berhasil diperbarui via API.")

	// Kembalikan judul asli
	firstBook.Title = "Investigasi & Audit Forensik Keuangan Negara"
	firstBook.DdcCode = "657.45 SUW i"
	db.Save(&firstBook)

	// 8. Test GET /api/v1/collections (Repositori PDF Digital) & View dengan Watermark
	reqCol, _ := http.NewRequest("GET", "/api/v1/collections", nil)
	reqCol.Header.Set("Authorization", "Bearer "+token)
	wCol := httptest.NewRecorder()
	r.ServeHTTP(wCol, reqCol)

	var colResp struct {
		Data []model.DigitalCollection `json:"data"`
	}
	_ = json.Unmarshal(wCol.Body.Bytes(), &colResp)

	if len(colResp.Data) == 0 {
		log.Fatalf("[TEST 7 FAILED] Koleksi digital kosong")
	}

	viewURL := fmt.Sprintf("/api/v1/collections/%d/view", colResp.Data[0].ID)
	reqView, _ := http.NewRequest("GET", viewURL, nil)
	reqView.Header.Set("Authorization", "Bearer "+token)
	wView := httptest.NewRecorder()
	r.ServeHTTP(wView, reqView)

	if wView.Code != http.StatusOK || !strings.Contains(wView.Body.String(), "watermark_text") {
		log.Fatalf("[TEST 7 FAILED] View PDF Watermarking gagal: %s", wView.Body.String())
	}
	fmt.Printf("[TEST 7 PASSED] In-App PDF Viewer berhasil memuat naskah digital dengan watermark keamanan BPK RI.\n")

	// Hapus dummy test visit
	db.Delete(&model.VisitReservation{}, noLetterVisit.ID)

	fmt.Println("=== SELURUH PENGUJIAN PHASE 5 BERHASIL 100% ===")
}
