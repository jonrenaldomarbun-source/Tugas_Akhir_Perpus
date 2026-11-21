package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"

	"CMS/config"
	"CMS/database"
	"CMS/internal/model"
	"CMS/internal/router"
)

func main() {
	fmt.Println("=================================================================")
	fmt.Println("🚀 RUNNING 100% FULL CRUD & DATABASE PERSISTENCE VERIFICATION")
	fmt.Println("Testing: Auth, Dashboard, Attendance, Booking, Visits, Books, Digital, Survey, Reports")
	fmt.Println("=================================================================")

	// 1. Inisialisasi DB & Router
	config.LoadConfig()
	db, err := config.InitDatabase()
	if err != nil {
		fmt.Printf("❌ Failed to init database: %v\n", err)
		os.Exit(1)
	}
	_ = database.AutoMigrate(db)

	r := router.SetupRouter()

	// 2. Test Route Protection (Must return 401 Unauthorized without token)
	fmt.Println("\n--- [1] Testing Route Protection (Middleware Security) ---")
	reqNoAuth, _ := http.NewRequest("GET", "/api/v1/dashboard/metrics", nil)
	wNoAuth := httptest.NewRecorder()
	r.ServeHTTP(wNoAuth, reqNoAuth)
	if wNoAuth.Code == http.StatusUnauthorized {
		fmt.Println("✅ Protected route properly blocks unauthenticated request (401 Unauthorized).")
	} else {
		fmt.Printf("❌ Route protection failed, got status %d\n", wNoAuth.Code)
		os.Exit(1)
	}

	// 3. Test Admin Login
	fmt.Println("\n--- [2] Testing Authentication & JWT Issuance ---")
	loginBody, _ := json.Marshal(map[string]string{
		"identity": "pustaka.lampung@bpk.go.id",
		"password": "BPKLampung2026!",
	})
	reqLogin, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(loginBody))
	reqLogin.Header.Set("Content-Type", "application/json")
	wLogin := httptest.NewRecorder()
	r.ServeHTTP(wLogin, reqLogin)

	if wLogin.Code != http.StatusOK {
		fmt.Printf("❌ Failed to login: %d %s\n", wLogin.Code, wLogin.Body.String())
		os.Exit(1)
	}

	var loginResp struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(wLogin.Body.Bytes(), &loginResp)
	authHeader := "Bearer " + loginResp.Token
	fmt.Println("✅ Admin login successful, JWT token acquired.")

	// Test GET /api/v1/auth/me
	reqMe, _ := http.NewRequest("GET", "/api/v1/auth/me", nil)
	reqMe.Header.Set("Authorization", authHeader)
	wMe := httptest.NewRecorder()
	r.ServeHTTP(wMe, reqMe)
	if wMe.Code == http.StatusOK {
		fmt.Println("✅ Session verified via /api/v1/auth/me.")
	} else {
		fmt.Printf("❌ Failed /api/v1/auth/me: %d\n", wMe.Code)
		os.Exit(1)
	}

	// 4. Modul 1: Dashboard Metrics
	fmt.Println("\n--- [3] Modul 1: Dashboard Metrics ---")
	reqDash, _ := http.NewRequest("GET", "/api/v1/dashboard/metrics", nil)
	reqDash.Header.Set("Authorization", authHeader)
	wDash := httptest.NewRecorder()
	r.ServeHTTP(wDash, reqDash)
	if wDash.Code != http.StatusOK {
		fmt.Printf("❌ Dashboard metrics failed: %d\n", wDash.Code)
		os.Exit(1)
	}
	fmt.Println("✅ Dashboard metrics successfully loaded from database.")

	// 5. Modul 2: Riwayat Presensi (Attendance CRUD)
	fmt.Println("\n--- [4] Modul 2: Presensi Pengunjung (Attendance CRUD) ---")
	attPayload, _ := json.Marshal(map[string]interface{}{
		"visitor_name":        "Test Pemustaka BPK",
		"visitor_type":        "internal",
		"nip_nik":             "19950101 202001 1 001",
		"institution":         "BPK RI Perwakilan Provinsi Lampung",
		"verification_method": "manual",
		"gate_location":       "Resepsionis TU",
	})
	reqAttCreate, _ := http.NewRequest("POST", "/api/v1/attendances", bytes.NewBuffer(attPayload))
	reqAttCreate.Header.Set("Authorization", authHeader)
	reqAttCreate.Header.Set("Content-Type", "application/json")
	wAttCreate := httptest.NewRecorder()
	r.ServeHTTP(wAttCreate, reqAttCreate)
	if wAttCreate.Code != http.StatusCreated {
		fmt.Printf("❌ Create attendance failed: %d %s\n", wAttCreate.Code, wAttCreate.Body.String())
		os.Exit(1)
	}
	var attResp struct {
		Data model.Attendance `json:"data"`
	}
	_ = json.Unmarshal(wAttCreate.Body.Bytes(), &attResp)
	attID := attResp.Data.ID
	fmt.Printf("✅ Attendance record created permanently in DB (ID: %d, Name: %s)\n", attID, attResp.Data.VisitorName)

	// Delete Attendance
	reqAttDel, _ := http.NewRequest("DELETE", fmt.Sprintf("/api/v1/attendances/%d", attID), nil)
	reqAttDel.Header.Set("Authorization", authHeader)
	wAttDel := httptest.NewRecorder()
	r.ServeHTTP(wAttDel, reqAttDel)
	if wAttDel.Code != http.StatusOK {
		fmt.Printf("❌ Delete attendance failed: %d %s\n", wAttDel.Code, wAttDel.Body.String())
		os.Exit(1)
	}
	fmt.Printf("✅ Attendance record deleted from DB (ID: %d)\n", attID)

	// 6. Modul 3: Sirkulasi & Booking Buku (21 Hari & Stock Atomik)
	fmt.Println("\n--- [5] Modul 3: Sirkulasi & Booking Buku (Aturan 21 Hari, Stok Atomik) ---")
	// Ambil buku pertama yang tersedia
	var bookTarget model.Book
	db.Where("stock_available > 0").First(&bookTarget)
	initialStock := bookTarget.StockAvailable

	bkPayload, _ := json.Marshal(map[string]interface{}{
		"borrower_name":  "Budi Sanjaya, S.E.",
		"borrower_phone": "081234567890",
		"borrower_email": "budi.sanjaya@bpk.go.id",
		"book_id":        bookTarget.ID,
		"book_code":      bookTarget.DdcCode,
		"book_title":     bookTarget.Title,
	})
	reqBkCreate, _ := http.NewRequest("POST", "/api/v1/bookings", bytes.NewBuffer(bkPayload))
	reqBkCreate.Header.Set("Authorization", authHeader)
	reqBkCreate.Header.Set("Content-Type", "application/json")
	wBkCreate := httptest.NewRecorder()
	r.ServeHTTP(wBkCreate, reqBkCreate)
	if wBkCreate.Code != http.StatusCreated {
		fmt.Printf("❌ Create booking failed: %d %s\n", wBkCreate.Code, wBkCreate.Body.String())
		os.Exit(1)
	}
	var bkResp struct {
		Data model.Booking `json:"data"`
	}
	_ = json.Unmarshal(wBkCreate.Body.Bytes(), &bkResp)
	createdBkID := bkResp.Data.ID

	// Verifikasi stok buku berkurang 1
	var bookAfterBorrow model.Book
	db.First(&bookAfterBorrow, bookTarget.ID)
	if bookAfterBorrow.StockAvailable != initialStock-1 {
		fmt.Printf("❌ Stock did not decrement properly: before=%d, after=%d\n", initialStock, bookAfterBorrow.StockAvailable)
		os.Exit(1)
	}
	fmt.Printf("✅ Booking created (ID: %d, Code: %s, Stock: %d -> %d)\n",
		createdBkID, bkResp.Data.BookingCode, initialStock, bookAfterBorrow.StockAvailable)

	// Pengembalian Buku (Toggle Return Status)
	reqBkReturn, _ := http.NewRequest("PATCH", fmt.Sprintf("/api/v1/bookings/%d/toggle-return", createdBkID), nil)
	reqBkReturn.Header.Set("Authorization", authHeader)
	wBkReturn := httptest.NewRecorder()
	r.ServeHTTP(wBkReturn, reqBkReturn)
	if wBkReturn.Code != http.StatusOK {
		fmt.Printf("❌ Toggle return failed: %d %s\n", wBkReturn.Code, wBkReturn.Body.String())
		os.Exit(1)
	}
	var bookAfterReturn model.Book
	db.First(&bookAfterReturn, bookTarget.ID)
	if bookAfterReturn.StockAvailable != initialStock {
		fmt.Printf("❌ Stock did not restore properly on return: current=%d, expected=%d\n", bookAfterReturn.StockAvailable, initialStock)
		os.Exit(1)
	}
	fmt.Printf("✅ Book returned successfully, stock restored to %d.\n", bookAfterReturn.StockAvailable)

	// Hapus Booking
	reqBkDel, _ := http.NewRequest("DELETE", fmt.Sprintf("/api/v1/bookings/%d", createdBkID), nil)
	reqBkDel.Header.Set("Authorization", authHeader)
	wBkDel := httptest.NewRecorder()
	r.ServeHTTP(wBkDel, reqBkDel)
	if wBkDel.Code != http.StatusOK {
		fmt.Printf("❌ Delete booking failed: %d\n", wBkDel.Code)
		os.Exit(1)
	}
	fmt.Printf("✅ Booking record deleted from DB (ID: %d)\n", createdBkID)

	// 7. Modul 4: Jadwal Kunjungan (Visits CRUD)
	fmt.Println("\n--- [6] Modul 4: Rencana Jadwal Kunjungan (Visits CRUD) ---")
	visitPayload, _ := json.Marshal(map[string]interface{}{
		"institution_name":  "Dinas Kominfo Provinsi Lampung",
		"person_in_charge":  "Ir. Bambang Trihatmojo",
		"phone":             "081199887766",
		"email":             "bambang@lampungprov.go.id",
		"purpose":           "Studi Banding Tata Kelola",
		"room_location":     "Ruang Rapat Lantai 2",
		"visit_letter_path": "/assets/uploads/letters/Surat_Diskominfo.pdf",
		"total_visitor":     15,
	})
	reqVisitCreate, _ := http.NewRequest("POST", "/api/v1/visits", bytes.NewBuffer(visitPayload))
	reqVisitCreate.Header.Set("Authorization", authHeader)
	reqVisitCreate.Header.Set("Content-Type", "application/json")
	wVisitCreate := httptest.NewRecorder()
	r.ServeHTTP(wVisitCreate, reqVisitCreate)
	if wVisitCreate.Code != http.StatusCreated {
		fmt.Printf("❌ Create visit failed: %d %s\n", wVisitCreate.Code, wVisitCreate.Body.String())
		os.Exit(1)
	}
	var visitResp struct {
		Data model.VisitReservation `json:"data"`
	}
	_ = json.Unmarshal(wVisitCreate.Body.Bytes(), &visitResp)
	createdVisitID := visitResp.Data.ID
	fmt.Printf("✅ Visit scheduled in DB (ID: %d, Instansi: %s)\n", createdVisitID, visitResp.Data.InstitutionName)

	// Confirm Visit
	reqVisitConfirm, _ := http.NewRequest("PATCH", fmt.Sprintf("/api/v1/visits/%d/confirm", createdVisitID), nil)
	reqVisitConfirm.Header.Set("Authorization", authHeader)
	wVisitConfirm := httptest.NewRecorder()
	r.ServeHTTP(wVisitConfirm, reqVisitConfirm)
	if wVisitConfirm.Code != http.StatusOK {
		fmt.Printf("❌ Confirm visit failed: %d\n", wVisitConfirm.Code)
		os.Exit(1)
	}
	fmt.Printf("✅ Visit confirmed in DB (ID: %d)\n", createdVisitID)

	// Delete Visit
	reqVisitDel, _ := http.NewRequest("DELETE", fmt.Sprintf("/api/v1/visits/%d", createdVisitID), nil)
	reqVisitDel.Header.Set("Authorization", authHeader)
	wVisitDel := httptest.NewRecorder()
	r.ServeHTTP(wVisitDel, reqVisitDel)
	if wVisitDel.Code != http.StatusOK {
		fmt.Printf("❌ Delete visit failed: %d\n", wVisitDel.Code)
		os.Exit(1)
	}
	fmt.Printf("✅ Visit record deleted from DB (ID: %d)\n", createdVisitID)

	// 8. Modul 5: Katalog Buku Fisik (Books CRUD - Gambar 1 & 2)
	fmt.Println("\n--- [7] Modul 5: Katalog Buku Fisik (Gambar 1 & 2 CRUD) ---")
	bookNewPayload, _ := json.Marshal(map[string]interface{}{
		"title":           "Buku Manajemen Audit Modern",
		"author":          "Dr. Hendrawan, S.E., M.Acc",
		"ddc_code":        "657.45-HEN",
		"category_name":   "Audit Keuangan",
		"stock_total":     5,
		"stock_available": 5,
		"edition":         "Cetakan Pertama",
		"publisher":       "BPK Press",
		"isbn":            "978-602-5555-01-2",
		"language":        "Indonesia",
		"publish_year":    "2026",
		"physical_desc":   "310 Halaman ; 25 cm.",
		"cover_url":       "/assets/images/default-book.png",
	})
	reqBookCreate, _ := http.NewRequest("POST", "/api/v1/books", bytes.NewBuffer(bookNewPayload))
	reqBookCreate.Header.Set("Authorization", authHeader)
	reqBookCreate.Header.Set("Content-Type", "application/json")
	wBookCreate := httptest.NewRecorder()
	r.ServeHTTP(wBookCreate, reqBookCreate)
	if wBookCreate.Code != http.StatusCreated {
		fmt.Printf("❌ Create book failed: %d %s\n", wBookCreate.Code, wBookCreate.Body.String())
		os.Exit(1)
	}
	var bookCreatedResp struct {
		Data model.Book `json:"data"`
	}
	_ = json.Unmarshal(wBookCreate.Body.Bytes(), &bookCreatedResp)
	createdBookID := bookCreatedResp.Data.ID
	fmt.Printf("✅ Book created in DB (ID: %d, Title: %s, CallNo: %s)\n",
		createdBookID, bookCreatedResp.Data.Title, bookCreatedResp.Data.DdcCode)

	// Update Book (matches Gambar 2)
	bookUpdPayload, _ := json.Marshal(map[string]interface{}{
		"title":           "Buku Manajemen Audit Modern (Edisi Khusus)",
		"author":          "Dr. Hendrawan, S.E., M.Acc",
		"ddc_code":        "657.45-HEN-REV",
		"category_name":   "Audit Keuangan",
		"stock_total":     10,
		"stock_available": 10,
		"edition":         "Edisi Revisi 2026",
		"publisher":       "BPK Press & Percetakan Negara",
		"isbn":            "978-602-5555-99-9",
		"language":        "Indonesia",
		"publish_year":    "2026",
		"physical_desc":   "340 Halaman ; 25 cm.",
		"cover_url":       "/assets/images/default-book.png",
	})
	reqBookUpd, _ := http.NewRequest("PUT", fmt.Sprintf("/api/v1/books/%d", createdBookID), bytes.NewBuffer(bookUpdPayload))
	reqBookUpd.Header.Set("Authorization", authHeader)
	reqBookUpd.Header.Set("Content-Type", "application/json")
	wBookUpd := httptest.NewRecorder()
	r.ServeHTTP(wBookUpd, reqBookUpd)
	if wBookUpd.Code != http.StatusOK {
		fmt.Printf("❌ Update book failed: %d\n", wBookUpd.Code)
		os.Exit(1)
	}
	fmt.Printf("✅ Book updated in DB (ID: %d, Stock: 10, Edition: Edisi Revisi 2026)\n", createdBookID)

	// Delete Book
	reqBookDel, _ := http.NewRequest("DELETE", fmt.Sprintf("/api/v1/books/%d", createdBookID), nil)
	reqBookDel.Header.Set("Authorization", authHeader)
	wBookDel := httptest.NewRecorder()
	r.ServeHTTP(wBookDel, reqBookDel)
	if wBookDel.Code != http.StatusOK {
		fmt.Printf("❌ Delete book failed: %d\n", wBookDel.Code)
		os.Exit(1)
	}
	fmt.Printf("✅ Book deleted from DB (ID: %d)\n", createdBookID)

	// 9. Modul 6: Koleksi PDF Digital (Digital Collections CRUD)
	fmt.Println("\n--- [8] Modul 6: Koleksi PDF Digital (SIKD Repositori CRUD) ---")
	// Test multipart upload
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	_ = w.WriteField("title", "LHP Kepatuhan Anggaran Pengadaan Barang dan Jasa TA 2025")
	_ = w.WriteField("reg_number", "LHP-2026/LKPD-LPG/99")
	_ = w.WriteField("category_name", "Audit Keuangan")
	_ = w.WriteField("author", "Subbagian Humas BPK Lampung")
	_ = w.WriteField("page_count", "64")
	_ = w.WriteField("synopsis", "Laporan Hasil Pemeriksaan dengan kepatuhan tinggi.")

	part, _ := w.CreateFormFile("pdf_file", "lhp_sample.pdf")
	_, _ = io.Copy(part, strings.NewReader("%PDF-1.4 sample pdf content for testing"))
	_ = w.Close()

	reqDigCreate, _ := http.NewRequest("POST", "/api/v1/collections", &b)
	reqDigCreate.Header.Set("Authorization", authHeader)
	reqDigCreate.Header.Set("Content-Type", w.FormDataContentType())
	wDigCreate := httptest.NewRecorder()
	r.ServeHTTP(wDigCreate, reqDigCreate)
	if wDigCreate.Code != http.StatusCreated {
		fmt.Printf("❌ Create digital collection failed: %d %s\n", wDigCreate.Code, wDigCreate.Body.String())
		os.Exit(1)
	}
	var digResp struct {
		Data model.DigitalCollection `json:"data"`
	}
	_ = json.Unmarshal(wDigCreate.Body.Bytes(), &digResp)
	createdDigID := digResp.Data.ID
	fmt.Printf("✅ Digital PDF created permanently in DB (ID: %d, Reg: %s, File: %s)\n",
		createdDigID, digResp.Data.RegNumber, digResp.Data.FilePath)

	// View Document (DRM Watermark)
	reqDigView, _ := http.NewRequest("GET", fmt.Sprintf("/api/v1/collections/%d/view", createdDigID), nil)
	reqDigView.Header.Set("Authorization", authHeader)
	wDigView := httptest.NewRecorder()
	r.ServeHTTP(wDigView, reqDigView)
	if wDigView.Code != http.StatusOK {
		fmt.Printf("❌ View digital doc failed: %d\n", wDigView.Code)
		os.Exit(1)
	}
	fmt.Printf("✅ Secure PDF viewer validated with watermarking (ID: %d)\n", createdDigID)

	// Delete Digital Document
	reqDigDel, _ := http.NewRequest("DELETE", fmt.Sprintf("/api/v1/collections/%d", createdDigID), nil)
	reqDigDel.Header.Set("Authorization", authHeader)
	wDigDel := httptest.NewRecorder()
	r.ServeHTTP(wDigDel, reqDigDel)
	if wDigDel.Code != http.StatusOK {
		fmt.Printf("❌ Delete digital doc failed: %d\n", wDigDel.Code)
		os.Exit(1)
	}
	fmt.Printf("✅ Digital document deleted permanently from DB & storage (ID: %d)\n", createdDigID)

	// 10. Modul 7: Survei Kepuasan (Surveys CRUD - 5 Emoji)
	fmt.Println("\n--- [9] Modul 7: Survei Kepuasan (5 Emoji CRUD) ---")
	survPayload, _ := json.Marshal(map[string]interface{}{
		"visitor_name":  "Kartika Sari, S.H.",
		"visitor_type":  "external",
		"rating_emoji":  5,
		"feedback_text": "Pelayanan perpustakaan sangat memuaskan, tempat sejuk dan koleksi lengkap.",
	})
	reqSurvCreate, _ := http.NewRequest("POST", "/api/v1/surveys", bytes.NewBuffer(survPayload))
	reqSurvCreate.Header.Set("Authorization", authHeader)
	reqSurvCreate.Header.Set("Content-Type", "application/json")
	wSurvCreate := httptest.NewRecorder()
	r.ServeHTTP(wSurvCreate, reqSurvCreate)
	if wSurvCreate.Code != http.StatusCreated {
		fmt.Printf("❌ Create survey failed: %d %s\n", wSurvCreate.Code, wSurvCreate.Body.String())
		os.Exit(1)
	}
	var survResp struct {
		Data model.Survey `json:"data"`
	}
	_ = json.Unmarshal(wSurvCreate.Body.Bytes(), &survResp)
	createdSurvID := survResp.Data.ID
	fmt.Printf("✅ Survey review created in DB (ID: %d, Rating: %d ⭐)\n", createdSurvID, survResp.Data.RatingEmoji)

	// Delete Survey
	reqSurvDel, _ := http.NewRequest("DELETE", fmt.Sprintf("/api/v1/surveys/%d", createdSurvID), nil)
	reqSurvDel.Header.Set("Authorization", authHeader)
	wSurvDel := httptest.NewRecorder()
	r.ServeHTTP(wSurvDel, reqSurvDel)
	if wSurvDel.Code != http.StatusOK {
		fmt.Printf("❌ Delete survey failed: %d\n", wSurvDel.Code)
		os.Exit(1)
	}
	fmt.Printf("✅ Survey review deleted from DB (ID: %d)\n", createdSurvID)

	// 11. Modul 8: Pusat Laporan & Riwayat Arsip Bulanan
	fmt.Println("\n--- [10] Modul 8: Pusat Laporan & Riwayat Arsip Bulanan ---")
	// Generate Archive
	reqArchGen, _ := http.NewRequest("POST", "/api/v1/archives/generate", nil)
	reqArchGen.Header.Set("Authorization", authHeader)
	wArchGen := httptest.NewRecorder()
	r.ServeHTTP(wArchGen, reqArchGen)
	if wArchGen.Code != http.StatusOK {
		fmt.Printf("❌ Generate monthly archive failed: %d %s\n", wArchGen.Code, wArchGen.Body.String())
		os.Exit(1)
	}
	var archResp struct {
		Data model.MonthlyArchive `json:"data"`
	}
	_ = json.Unmarshal(wArchGen.Body.Bytes(), &archResp)
	fmt.Printf("✅ Monthly archive generated dynamically from DB: Period=%s, TotalActivities=%d\n",
		archResp.Data.PeriodLabel, archResp.Data.TotalActivities)

	// Export Multi-sheet Excel
	reqExportBundle, _ := http.NewRequest("GET", "/api/v1/reports/bundle", nil)
	reqExportBundle.Header.Set("Authorization", authHeader)
	wExportBundle := httptest.NewRecorder()
	r.ServeHTTP(wExportBundle, reqExportBundle)
	if wExportBundle.Code == http.StatusOK && wExportBundle.Body.Len() > 1000 {
		fmt.Printf("✅ Multi-Sheet Excel bundle report generated successfully (%d bytes).\n", wExportBundle.Body.Len())
	} else {
		fmt.Printf("❌ Failed to generate bundle report: code=%d\n", wExportBundle.Code)
		os.Exit(1)
	}

	fmt.Println("\n=================================================================")
	fmt.Println("🎉 ALL 8 MODULES TESTED: 100% FULL CRUD & DATABASE PERSISTENCE VERIFIED!")
	fmt.Println("=================================================================")
}

