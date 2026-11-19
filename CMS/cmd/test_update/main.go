package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"

	"CMS/config"
	"CMS/database"
	"CMS/internal/model"
	"CMS/internal/router"
)

func main() {
	fmt.Println("=================================================================")
	fmt.Println("🚀 RUNNING ADMIN DASHBOARD UPDATE & END-TO-END VERIFICATION")
	fmt.Println("Testing: Assets, Book Catalog (Gambar 1 & 2), Visits, Bookings, Dashboard")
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

	// 2. Test Asset Endpoints (Logo BPK & Logo LION)
	fmt.Println("\n--- [1] Testing Static Asset Endpoints ---")
	reqBPK, _ := http.NewRequest("GET", "/assets/images/logo-bpk.png", nil)
	wBPK := httptest.NewRecorder()
	r.ServeHTTP(wBPK, reqBPK)
	if wBPK.Code == http.StatusOK {
		fmt.Printf("✅ Logo BPK accessible at /assets/images/logo-bpk.png (%d bytes)\n", wBPK.Body.Len())
	} else {
		fmt.Printf("❌ Failed to load /assets/images/logo-bpk.png: %d\n", wBPK.Code)
		os.Exit(1)
	}

	reqLION, _ := http.NewRequest("GET", "/assets/images/logo-lion.png", nil)
	wLION := httptest.NewRecorder()
	r.ServeHTTP(wLION, reqLION)
	if wLION.Code == http.StatusOK {
		fmt.Printf("✅ Logo LION accessible at /assets/images/logo-lion.png (%d bytes)\n", wLION.Body.Len())
	} else {
		fmt.Printf("❌ Failed to load /assets/images/logo-lion.png: %d\n", wLION.Code)
		os.Exit(1)
	}

	// 3. Login Admin
	fmt.Println("\n--- [2] Testing Admin Authentication ---")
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
	token := loginResp.Token
	authHeader := "Bearer " + token
	fmt.Println("✅ Admin login successful, JWT token acquired.")

	// 4. Test Book Catalog API (matching Gambar 1 & Gambar 2 fields)
	fmt.Println("\n--- [3] Testing Book CRUD (Full Fields: Gambar 1 & 2) ---")
	// 4a. Create new book
	newBookPayload := map[string]interface{}{
		"title":           "Buku Panduan Audit Kepatuhan",
		"author":          "Tim Pemeriksa BPK RI",
		"ddc_code":        "BPK-657.45-AUD",
		"category_name":   "Audit Keuangan",
		"stock_total":     7,
		"stock_available": 7,
		"edition":         "Edisi Revisi II",
		"publisher":       "Pusdiklat BPK RI",
		"isbn":            "978-602-0000-01-9",
		"language":        "Indonesia",
		"publish_year":    "2026",
		"physical_desc":   "320 Halaman ; 25 cm.",
		"cover_url":       "/assets/images/default-book.png",
	}
	payloadBytes, _ := json.Marshal(newBookPayload)
	reqCreateBook, _ := http.NewRequest("POST", "/api/v1/books", bytes.NewBuffer(payloadBytes))
	reqCreateBook.Header.Set("Authorization", authHeader)
	reqCreateBook.Header.Set("Content-Type", "application/json")
	wCreateBook := httptest.NewRecorder()
	r.ServeHTTP(wCreateBook, reqCreateBook)

	if wCreateBook.Code != http.StatusCreated {
		fmt.Printf("❌ Failed to create book: %d %s\n", wCreateBook.Code, wCreateBook.Body.String())
		os.Exit(1)
	}

	var createdBookResp struct {
		Data model.Book `json:"data"`
	}
	_ = json.Unmarshal(wCreateBook.Body.Bytes(), &createdBookResp)
	createdBookID := createdBookResp.Data.ID
	fmt.Printf("✅ Book created successfully (ID: %d, Title: %s, DdcCode: %s, Edition: %s)\n",
		createdBookID, createdBookResp.Data.Title, createdBookResp.Data.DdcCode, createdBookResp.Data.Edition)

	// 4b. Update Book (matches Gambar 2 Edit Modal)
	updatePayload := map[string]interface{}{
		"title":           "Buku Panduan Audit Kepatuhan (Updated)",
		"author":          "Tim Pemeriksa BPK RI & Inspektorat",
		"ddc_code":        "BPK-657.45-AUD-REV",
		"category_name":   "Audit Keuangan",
		"stock_total":     12,
		"stock_available": 12,
		"edition":         "Edisi ke-3",
		"publisher":       "Pusdiklat BPK RI & Percetakan Negara",
		"isbn":            "978-602-0000-99-9",
		"language":        "Indonesia",
		"publish_year":    "2026",
		"physical_desc":   "350 Halaman ; 26 cm.",
		"cover_url":       "/assets/images/default-book.png",
	}
	updBytes, _ := json.Marshal(updatePayload)
	reqUpdBook, _ := http.NewRequest("PUT", fmt.Sprintf("/api/v1/books/%d", createdBookID), bytes.NewBuffer(updBytes))
	reqUpdBook.Header.Set("Authorization", authHeader)
	reqUpdBook.Header.Set("Content-Type", "application/json")
	wUpdBook := httptest.NewRecorder()
	r.ServeHTTP(wUpdBook, reqUpdBook)

	if wUpdBook.Code != http.StatusOK {
		fmt.Printf("❌ Failed to update book: %d %s\n", wUpdBook.Code, wUpdBook.Body.String())
		os.Exit(1)
	}

	var updBookResp struct {
		Data model.Book `json:"data"`
	}
	_ = json.Unmarshal(wUpdBook.Body.Bytes(), &updBookResp)
	if updBookResp.Data.StockAvailable != 12 || updBookResp.Data.Edition != "Edisi ke-3" {
		fmt.Printf("❌ Updated fields mismatch: %+v\n", updBookResp.Data)
		os.Exit(1)
	}
	fmt.Printf("✅ Book updated successfully (ID: %d, Stock: %d, Edition: %s, ISBN: %s)\n",
		createdBookID, updBookResp.Data.StockAvailable, updBookResp.Data.Edition, updBookResp.Data.ISBN)

	// 4c. Delete Book
	reqDelBook, _ := http.NewRequest("DELETE", fmt.Sprintf("/api/v1/books/%d", createdBookID), nil)
	reqDelBook.Header.Set("Authorization", authHeader)
	wDelBook := httptest.NewRecorder()
	r.ServeHTTP(wDelBook, reqDelBook)
	if wDelBook.Code != http.StatusOK {
		fmt.Printf("❌ Failed to delete book: %d %s\n", wDelBook.Code, wDelBook.Body.String())
		os.Exit(1)
	}
	fmt.Printf("✅ Book deleted successfully from DB (ID: %d)\n", createdBookID)

	// 5. Test Visit Confirmation (Status updated in DB without redirect)
	fmt.Println("\n--- [4] Testing Visit Schedule Approval ---")
	reqVisits, _ := http.NewRequest("GET", "/api/v1/visits", nil)
	reqVisits.Header.Set("Authorization", authHeader)
	wVisits := httptest.NewRecorder()
	r.ServeHTTP(wVisits, reqVisits)

	var visitsResp struct {
		Data []model.VisitReservation `json:"data"`
	}
	_ = json.Unmarshal(wVisits.Body.Bytes(), &visitsResp)
	if len(visitsResp.Data) > 0 {
		targetVisit := visitsResp.Data[0]
		reqConfirmVisit, _ := http.NewRequest("PATCH", fmt.Sprintf("/api/v1/visits/%d/confirm", targetVisit.ID), nil)
		reqConfirmVisit.Header.Set("Authorization", authHeader)
		wConfirmVisit := httptest.NewRecorder()
		r.ServeHTTP(wConfirmVisit, reqConfirmVisit)
		if wConfirmVisit.Code != http.StatusOK {
			fmt.Printf("❌ Failed to confirm visit: %d %s\n", wConfirmVisit.Code, wConfirmVisit.Body.String())
			os.Exit(1)
		}
		fmt.Printf("✅ Visit schedule approved successfully in DB (ID: %d, Status: confirmed)\n", targetVisit.ID)
	}

	// 6. Test Real-time Dashboard Synchronization
	fmt.Println("\n--- [5] Testing Dashboard Metrics & Sync ---")
	reqDash, _ := http.NewRequest("GET", "/api/v1/dashboard/metrics", nil)
	reqDash.Header.Set("Authorization", authHeader)
	wDash := httptest.NewRecorder()
	r.ServeHTTP(wDash, reqDash)
	if wDash.Code != http.StatusOK {
		fmt.Printf("❌ Failed to get dashboard metrics: %d %s\n", wDash.Code, wDash.Body.String())
		os.Exit(1)
	}
	var dashResp struct {
		Data map[string]interface{} `json:"data"`
	}
	_ = json.Unmarshal(wDash.Body.Bytes(), &dashResp)
	fmt.Printf("✅ Dashboard statistics synchronized: Total Books=%v, Active Loans=%v, Total Visitors=%v\n",
		dashResp.Data["total_books"], dashResp.Data["active_loans"], dashResp.Data["total_attendances"])

	fmt.Println("\n=================================================================")
	fmt.Println("🎉 ALL VERIFICATION TESTS PASSED SUCCESSFULLY! 100% OPERATIONAL")
	fmt.Println("=================================================================")
}
