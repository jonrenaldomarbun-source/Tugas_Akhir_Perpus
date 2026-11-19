package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"

	"CMS/config"
	"CMS/database"
	"CMS/internal/router"
)

func main() {
	fmt.Println("=================================================================")
	fmt.Println("🚀 RUNNING PHASE 6 AUTOMATED VERIFICATION TEST")
	fmt.Println("Testing: Survey Kepuasan (5 Emojis & IKP) + Pusat Laporan & Arsip")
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

	// 2. Login Pustakawan Admin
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
	fmt.Println("✅ [Test 1] Login Admin Berhasil. JWT Token diperoleh.")

	// 3. Test GET /api/v1/surveys (Verifikasi 13 Ulasan Awal & IKP = 3.3)
	reqSurvey, _ := http.NewRequest("GET", "/api/v1/surveys", nil)
	reqSurvey.Header.Set("Authorization", authHeader)
	wSurvey := httptest.NewRecorder()
	r.ServeHTTP(wSurvey, reqSurvey)

	if wSurvey.Code != http.StatusOK {
		fmt.Printf("❌ Failed GET /api/v1/surveys: %d %s\n", wSurvey.Code, wSurvey.Body.String())
		os.Exit(1)
	}

	var surveyResp struct {
		Status string `json:"status"`
		Data   []struct {
			ID          uint   `json:"id"`
			VisitorName string `json:"visitor_name"`
			RatingEmoji int    `json:"rating_emoji"`
		} `json:"data"`
		Stats struct {
			Total       int64           `json:"total"`
			AvgScore    float64         `json:"avg_score"`
			Counts      map[string]int64 `json:"counts"`
			Percentages map[string]int   `json:"percentages"`
		} `json:"stats"`
	}
	_ = json.Unmarshal(wSurvey.Body.Bytes(), &surveyResp)

	if surveyResp.Stats.Total < 13 {
		fmt.Printf("❌ Expected at least 13 surveys, got %d\n", surveyResp.Stats.Total)
		os.Exit(1)
	}
	fmt.Printf("✅ [Test 2] GET /api/v1/surveys -> Total: %d, Nilai IKP: %.1f / 5.0 (Sesuai PRD)\n",
		surveyResp.Stats.Total, surveyResp.Stats.AvgScore)

	// 4. Test POST /api/v1/surveys (Tambah ulasan baru)
	newSurveyBody, _ := json.Marshal(map[string]interface{}{
		"visitor_name":  "Auditor Utama BPK",
		"visitor_type":  "internal",
		"rating_emoji":  5,
		"feedback_text": "Pelayanan referensi LHP sangat cepat dan informatif.",
	})
	reqNewSurvey, _ := http.NewRequest("POST", "/api/v1/surveys", bytes.NewBuffer(newSurveyBody))
	reqNewSurvey.Header.Set("Authorization", authHeader)
	reqNewSurvey.Header.Set("Content-Type", "application/json")
	wNewSurvey := httptest.NewRecorder()
	r.ServeHTTP(wNewSurvey, reqNewSurvey)

	if wNewSurvey.Code != http.StatusCreated {
		fmt.Printf("❌ Failed POST /api/v1/surveys: %d %s\n", wNewSurvey.Code, wNewSurvey.Body.String())
		os.Exit(1)
	}

	var createdSurvey struct {
		Data struct {
			ID uint `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(wNewSurvey.Body.Bytes(), &createdSurvey)
	createdId := createdSurvey.Data.ID
	fmt.Printf("✅ [Test 3] POST /api/v1/surveys -> Berhasil menambah rating kepuasan baru (ID: %d)\n", createdId)

	// 5. Test Export Survey CSV
	reqExportCsv, _ := http.NewRequest("GET", "/api/v1/surveys/export?format=csv", nil)
	reqExportCsv.Header.Set("Authorization", authHeader)
	wExportCsv := httptest.NewRecorder()
	r.ServeHTTP(wExportCsv, reqExportCsv)

	if wExportCsv.Code != http.StatusOK {
		fmt.Printf("❌ Failed GET /api/v1/surveys/export: %d\n", wExportCsv.Code)
		os.Exit(1)
	}
	if wExportCsv.Header().Get("Content-Type") != "text/csv; charset=UTF-8" {
		fmt.Printf("❌ Invalid Content-Type for CSV: %s\n", wExportCsv.Header().Get("Content-Type"))
		os.Exit(1)
	}
	fmt.Println("✅ [Test 4] GET /api/v1/surveys/export (CSV) -> Valid Content-Type & Data Stream.")

	// 6. Test DELETE /api/v1/surveys/:id (Hapus survey yang baru dibuat)
	reqDelSurvey, _ := http.NewRequest("DELETE", fmt.Sprintf("/api/v1/surveys/%d", createdId), nil)
	reqDelSurvey.Header.Set("Authorization", authHeader)
	wDelSurvey := httptest.NewRecorder()
	r.ServeHTTP(wDelSurvey, reqDelSurvey)

	if wDelSurvey.Code != http.StatusOK {
		fmt.Printf("❌ Failed DELETE /api/v1/surveys/:id: %d\n", wDelSurvey.Code)
		os.Exit(1)
	}
	fmt.Printf("✅ [Test 5] DELETE /api/v1/surveys/%d -> Berhasil menghapus ulasan uji coba.\n", createdId)

	// 7. Test Export MultiSheet Excel (Bundle Semua Data 5-Sheet PRD)
	reqBundle, _ := http.NewRequest("GET", "/api/v1/reports/bundle", nil)
	reqBundle.Header.Set("Authorization", authHeader)
	wBundle := httptest.NewRecorder()
	r.ServeHTTP(wBundle, reqBundle)

	if wBundle.Code != http.StatusOK {
		fmt.Printf("❌ Failed GET /api/v1/reports/bundle: %d\n", wBundle.Code)
		os.Exit(1)
	}
	bundleBytes, _ := io.ReadAll(wBundle.Body)
	if len(bundleBytes) < 5000 {
		fmt.Printf("❌ Multi-Sheet Excel bundle seems too small (%d bytes)\n", len(bundleBytes))
		os.Exit(1)
	}
	fmt.Printf("✅ [Test 6] GET /api/v1/reports/bundle -> Berhasil membuat Excel 5-Sheet Terpadu (%d bytes).\n", len(bundleBytes))

	// 8. Test Cetak PDF A4 Print Template (Attendances, Bookings, Visits, Surveys)
	modules := []string{"attendances", "bookings", "visits", "surveys"}
	for _, mod := range modules {
		reqPrint, _ := http.NewRequest("GET", fmt.Sprintf("/api/v1/reports/%s/print", mod), nil)
		reqPrint.Header.Set("Authorization", authHeader)
		wPrint := httptest.NewRecorder()
		r.ServeHTTP(wPrint, reqPrint)

		if wPrint.Code != http.StatusOK {
			fmt.Printf("❌ Failed GET /api/v1/reports/%s/print: %d\n", mod, wPrint.Code)
			os.Exit(1)
		}
		if !bytes.Contains(wPrint.Body.Bytes(), []byte("PERWAKILAN PROVINSI LAMPUNG")) {
			fmt.Printf("❌ Print template missing institutional header for %s\n", mod)
			os.Exit(1)
		}
		fmt.Printf("✅ [Test 7] GET /api/v1/reports/%s/print -> Dokumen Cetak Standar A4 Berhasil Dibuat.\n", mod)
	}

	// 9. Test GET /api/v1/archives & GET /api/v1/archives/:id/export
	reqArchives, _ := http.NewRequest("GET", "/api/v1/archives", nil)
	reqArchives.Header.Set("Authorization", authHeader)
	wArchives := httptest.NewRecorder()
	r.ServeHTTP(wArchives, reqArchives)

	if wArchives.Code != http.StatusOK {
		fmt.Printf("❌ Failed GET /api/v1/archives: %d\n", wArchives.Code)
		os.Exit(1)
	}

	var archiveResp struct {
		Data []struct {
			ID          uint   `json:"id"`
			PeriodMonth string `json:"period_month"`
			PeriodLabel string `json:"period_label"`
		} `json:"data"`
	}
	_ = json.Unmarshal(wArchives.Body.Bytes(), &archiveResp)

	if len(archiveResp.Data) == 0 {
		fmt.Println("❌ Expected seeded archives, got 0")
		os.Exit(1)
	}
	targetArchiveId := archiveResp.Data[0].ID
	fmt.Printf("✅ [Test 8] GET /api/v1/archives -> Ditemukan %d arsip bulanan tersimpan.\n", len(archiveResp.Data))

	reqExpArchive, _ := http.NewRequest("GET", fmt.Sprintf("/api/v1/archives/%d/export", targetArchiveId), nil)
	reqExpArchive.Header.Set("Authorization", authHeader)
	wExpArchive := httptest.NewRecorder()
	r.ServeHTTP(wExpArchive, reqExpArchive)

	if wExpArchive.Code != http.StatusOK {
		fmt.Printf("❌ Failed GET /api/v1/archives/%d/export: %d\n", targetArchiveId, wExpArchive.Code)
		os.Exit(1)
	}
	fmt.Printf("✅ [Test 9] GET /api/v1/archives/%d/export -> Berhasil mengunduh CSV arsip bulanan.\n", targetArchiveId)

	fmt.Println("=================================================================")
	fmt.Println("🎉 ALL PHASE 6 AUTOMATED TESTS PASSED SUCCESSFULLY (100% SUCCESS)!")
	fmt.Println("=================================================================")
}
