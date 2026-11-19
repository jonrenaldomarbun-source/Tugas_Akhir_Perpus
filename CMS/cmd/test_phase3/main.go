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

	fmt.Println("=== PENGUJIAN MODUL PHASE 3: DASHBOARD & DAFTAR HADIR ===")

	// Login untuk dapatkan token Admin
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
	if token == "" {
		log.Fatalf("Login gagal saat pengujian")
	}

	// 1. Test GET /api/v1/dashboard/metrics
	reqMetrics, _ := http.NewRequest("GET", "/api/v1/dashboard/metrics", nil)
	reqMetrics.Header.Set("Authorization", "Bearer "+token)
	wMetrics := httptest.NewRecorder()
	r.ServeHTTP(wMetrics, reqMetrics)

	if wMetrics.Code != http.StatusOK {
		log.Fatalf("[TEST 1 FAILED] GET /dashboard/metrics status %d, body: %s", wMetrics.Code, wMetrics.Body.String())
	}

	var metricResp struct {
		Status string `json:"status"`
		Data   struct {
			ActiveBorrows       int64   `json:"active_borrows"`
			OverdueCount        int64   `json:"overdue_count"`
			FaceAttendanceCount int64   `json:"face_attendance_count"`
			IkpScore            float64 `json:"ikp_score"`
			TotalBooks          int64   `json:"total_books"`
		} `json:"data"`
	}
	_ = json.Unmarshal(wMetrics.Body.Bytes(), &metricResp)
	fmt.Printf("[TEST 1 PASSED] Metrik Dashboard Real-Time: Peminjaman Aktif=%d, Overdue=%d, Face Recog Presensi=%d, IKP=%.1f, Total Buku=%d\n",
		metricResp.Data.ActiveBorrows, metricResp.Data.OverdueCount, metricResp.Data.FaceAttendanceCount, metricResp.Data.IkpScore, metricResp.Data.TotalBooks)

	// 2. Test GET /api/v1/attendances
	reqAtt, _ := http.NewRequest("GET", "/api/v1/attendances", nil)
	reqAtt.Header.Set("Authorization", "Bearer "+token)
	wAtt := httptest.NewRecorder()
	r.ServeHTTP(wAtt, reqAtt)

	if wAtt.Code != http.StatusOK {
		log.Fatalf("[TEST 2 FAILED] GET /attendances status %d", wAtt.Code)
	}

	var attResp struct {
		Status string `json:"status"`
		Data   []struct {
			ID          uint   `json:"id"`
			VisitorName string `json:"visitor_name"`
			VisitorType string `json:"visitor_type"`
		} `json:"data"`
		Meta struct {
			Total int64 `json:"total"`
		} `json:"meta"`
	}
	_ = json.Unmarshal(wAtt.Body.Bytes(), &attResp)
	if len(attResp.Data) == 0 {
		log.Fatalf("[TEST 2 FAILED] Data presensi kosong")
	}
	fmt.Printf("[TEST 2 PASSED] GET /attendances berhasil memuat %d rekaman buku tamu (Total: %d)\n", len(attResp.Data), attResp.Meta.Total)

	// 3. Test POST /api/v1/attendances (Presensi Manual Baru)
	newAttPayload := []byte(`{
		"visitor_name": "Ir. Joko Susilo, M.T.",
		"visitor_type": "external",
		"nip_nik": "19750820 200212 1 003",
		"institution": "Dinas Bina Marga Provinsi Lampung",
		"verification_method": "manual",
		"gate_location": "Resepsionis TU"
	}`)
	reqNewAtt, _ := http.NewRequest("POST", "/api/v1/attendances", bytes.NewBuffer(newAttPayload))
	reqNewAtt.Header.Set("Content-Type", "application/json")
	reqNewAtt.Header.Set("Authorization", "Bearer "+token)
	wNewAtt := httptest.NewRecorder()
	r.ServeHTTP(wNewAtt, reqNewAtt)

	if wNewAtt.Code != http.StatusCreated {
		log.Fatalf("[TEST 3 FAILED] POST /attendances status %d, body: %s", wNewAtt.Code, wNewAtt.Body.String())
	}
	fmt.Println("[TEST 3 PASSED] POST /attendances berhasil mencatat presensi manual tamu baru.")

	// 4. Test Search /api/v1/attendances?search=Joko
	reqSearch, _ := http.NewRequest("GET", "/api/v1/attendances?search=Joko", nil)
	reqSearch.Header.Set("Authorization", "Bearer "+token)
	wSearch := httptest.NewRecorder()
	r.ServeHTTP(wSearch, reqSearch)

	if wSearch.Code != http.StatusOK || !strings.Contains(wSearch.Body.String(), "Joko Susilo") {
		log.Fatalf("[TEST 4 FAILED] Pencarian presensi 'Joko' gagal: %s", wSearch.Body.String())
	}
	fmt.Println("[TEST 4 PASSED] Pencarian presensi 'Joko' berhasil menemukan data.")

	// 5. Test Export Excel /api/v1/attendances/export
	reqExport, _ := http.NewRequest("GET", "/api/v1/attendances/export", nil)
	reqExport.Header.Set("Authorization", "Bearer "+token)
	wExport := httptest.NewRecorder()
	r.ServeHTTP(wExport, reqExport)

	if wExport.Code != http.StatusOK {
		log.Fatalf("[TEST 5 FAILED] GET /attendances/export status %d", wExport.Code)
	}
	contentType := wExport.Header().Get("Content-Type")
	contentLength := len(wExport.Body.Bytes())
	if !strings.Contains(contentType, "spreadsheetml.sheet") || contentLength < 1000 {
		log.Fatalf("[TEST 5 FAILED] Export Excel format tidak valid: type=%s, size=%d bytes", contentType, contentLength)
	}
	fmt.Printf("[TEST 5 PASSED] GET /attendances/export berhasil menghasilkan file Excel resmi (%d bytes, type: %s)\n", contentLength, contentType)

	fmt.Println("=== SELURUH PENGUJIAN PHASE 3 BERHASIL 100% ===")
}

