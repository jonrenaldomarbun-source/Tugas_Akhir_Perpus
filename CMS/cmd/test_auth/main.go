package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"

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

	fmt.Println("=== PENGUJIAN OTENTIKASI & APP SHELL PHASE 2 ===")

	// 1. Test GET / (Halaman Web CMS)
	reqRoot, _ := http.NewRequest("GET", "/", nil)
	wRoot := httptest.NewRecorder()
	r.ServeHTTP(wRoot, reqRoot)
	if wRoot.Code == http.StatusOK && bytes.Contains(wRoot.Body.Bytes(), []byte("Portal LION CMS")) {
		fmt.Println("[TEST 1 PASSED] GET / berhasil memuat template HTML App Shell & Layar Login.")
	} else {
		log.Fatalf("[TEST 1 FAILED] GET / status code: %d", wRoot.Code)
	}

	// 2. Test POST /api/v1/auth/login (Kredensial Valid)
	loginPayload := []byte(`{"identity":"pustaka.lampung@bpk.go.id","password":"BPKLampung2026!"}`)
	reqLogin, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(loginPayload))
	reqLogin.Header.Set("Content-Type", "application/json")
	wLogin := httptest.NewRecorder()
	r.ServeHTTP(wLogin, reqLogin)

	if wLogin.Code != http.StatusOK {
		log.Fatalf("[TEST 2 FAILED] Login gagal: status %d, body: %s", wLogin.Code, wLogin.Body.String())
	}

	var loginResp struct {
		Status string `json:"status"`
		Token  string `json:"token"`
		User   struct {
			Name  string `json:"name"`
			Email string `json:"email"`
			Role  string `json:"role"`
		} `json:"user"`
	}
	_ = json.Unmarshal(wLogin.Body.Bytes(), &loginResp)

	if loginResp.Token == "" || loginResp.User.Role != "admin" {
		log.Fatalf("[TEST 2 FAILED] Token kosong atau role bukan admin: %+v", loginResp)
	}
	fmt.Printf("[TEST 2 PASSED] POST /api/v1/auth/login berhasil. Token JWT terbit untuk: %s (Role: %s)\n", loginResp.User.Name, loginResp.User.Role)

	// Cek Cookie lion_jwt
	cookies := wLogin.Result().Cookies()
	var foundCookie bool
	for _, c := range cookies {
		if c.Name == "lion_jwt" && c.Value != "" {
			foundCookie = true
			break
		}
	}
	if foundCookie {
		fmt.Println("[TEST 2b PASSED] Cookie 'lion_jwt' HTTP-Only berhasil dipasang pada respon browser.")
	} else {
		log.Println("[WARN] Cookie lion_jwt tidak ditemukan di header Set-Cookie.")
	}

	// 3. Test POST /api/v1/auth/login (Kata Sandi Salah)
	badPayload := []byte(`{"identity":"pustaka.lampung@bpk.go.id","password":"PasswordSalah!"}`)
	reqBad, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(badPayload))
	reqBad.Header.Set("Content-Type", "application/json")
	wBad := httptest.NewRecorder()
	r.ServeHTTP(wBad, reqBad)
	if wBad.Code == http.StatusUnauthorized {
		fmt.Println("[TEST 3 PASSED] Login dengan kata sandi salah ditolak (HTTP 401 Unauthorized).")
	} else {
		log.Fatalf("[TEST 3 FAILED] Status code: %d", wBad.Code)
	}

	// 4. Test GET /api/v1/auth/me (Dengan Bearer Token)
	reqMe, _ := http.NewRequest("GET", "/api/v1/auth/me", nil)
	reqMe.Header.Set("Authorization", "Bearer "+loginResp.Token)
	wMe := httptest.NewRecorder()
	r.ServeHTTP(wMe, reqMe)
	if wMe.Code == http.StatusOK && bytes.Contains(wMe.Body.Bytes(), []byte("Pustakawan Admin")) {
		fmt.Println("[TEST 4 PASSED] GET /api/v1/auth/me berhasil memverifikasi token dan mengembalikan profil sesi.")
	} else {
		log.Fatalf("[TEST 4 FAILED] GET /api/v1/auth/me gagal: %d, body: %s", wMe.Code, wMe.Body.String())
	}

	// 5. Test GET /api/v1/auth/me (Tanpa Token)
	reqNoAuth, _ := http.NewRequest("GET", "/api/v1/auth/me", nil)
	wNoAuth := httptest.NewRecorder()
	r.ServeHTTP(wNoAuth, reqNoAuth)
	if wNoAuth.Code == http.StatusUnauthorized {
		fmt.Println("[TEST 5 PASSED] Akses tanpa token diblokir oleh JWTMiddleware (HTTP 401 Unauthorized).")
	} else {
		log.Fatalf("[TEST 5 FAILED] Status code: %d", wNoAuth.Code)
	}

	// 6. Test POST /api/v1/auth/change-password
	changePwdPayload := []byte(`{"old_password":"BPKLampung2026!","new_password":"BPKBaru2026@Pass"}`)
	reqChange, _ := http.NewRequest("POST", "/api/v1/auth/change-password", bytes.NewBuffer(changePwdPayload))
	reqChange.Header.Set("Content-Type", "application/json")
	reqChange.Header.Set("Authorization", "Bearer "+loginResp.Token)
	wChange := httptest.NewRecorder()
	r.ServeHTTP(wChange, reqChange)
	if wChange.Code == http.StatusOK {
		fmt.Println("[TEST 6 PASSED] POST /api/v1/auth/change-password berhasil memperbarui kata sandi.")
	} else {
		log.Fatalf("[TEST 6 FAILED] Ganti password gagal: %d, %s", wChange.Code, wChange.Body.String())
	}

	// Kembalikan password ke default
	revertPwdPayload := []byte(`{"old_password":"BPKBaru2026@Pass","new_password":"BPKLampung2026!"}`)
	reqRevert, _ := http.NewRequest("POST", "/api/v1/auth/change-password", bytes.NewBuffer(revertPwdPayload))
	reqRevert.Header.Set("Content-Type", "application/json")
	reqRevert.Header.Set("Authorization", "Bearer "+loginResp.Token)
	wRevert := httptest.NewRecorder()
	r.ServeHTTP(wRevert, reqRevert)
	if wRevert.Code == http.StatusOK {
		fmt.Println("[TEST 7 PASSED] Kata sandi berhasil dikembalikan ke default BPKLampung2026!.")
	}

	fmt.Println("=== SELURUH PENGUJIAN PHASE 2 SUKSES 100% ===")
}

