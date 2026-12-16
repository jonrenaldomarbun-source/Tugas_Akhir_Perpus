package service

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"

	"CMS/config"
	"CMS/internal/dto"
	"CMS/internal/model"
	"CMS/internal/repository"
	"CMS/internal/utils"
)

type faceChallengeEntry struct {
	Challenge string
	ExpiresAt time.Time
}

// FaceAuthService mengelola pendaftaran, verifikasi 1:1, liveness challenge, dan penghapusan data wajah
type FaceAuthService struct {
	authRepo    *repository.AuthRepository
	faceRepo    *repository.FaceRepository
	authService *AuthService
	sidecar     FaceSidecarClient

	challengeMu sync.Mutex
	challenges  map[string]faceChallengeEntry
}

func NewFaceAuthService(
	authRepo *repository.AuthRepository,
	faceRepo *repository.FaceRepository,
	authService *AuthService,
	sidecar FaceSidecarClient,
) *FaceAuthService {
	return &FaceAuthService{
		authRepo:    authRepo,
		faceRepo:    faceRepo,
		authService: authService,
		sidecar:     sidecar,
		challenges:  make(map[string]faceChallengeEntry),
	}
}

// GenerateChallenge membuat tantangan liveness acak berumur pendek untuk sesi login wajah
func (s *FaceAuthService) GenerateChallenge() (*dto.FaceChallengeResponse, *ServiceError) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal membuat sesi tantangan liveness"}
	}
	token := hex.EncodeToString(buf)

	// Pilih tantangan sederhana agar mudah diikuti di kamera HP maupun webcam
	options := []struct {
		code        string
		instruction string
	}{
		{"none", "Hadapkan wajah ke kamera dan pastikan pencahayaan cukup"},
		{"turn_left", "Hadap kamera lalu tolehkan kepala sedikit ke kiri"},
		{"turn_right", "Hadap kamera lalu tolehkan kepala sedikit ke kanan"},
	}
	chosen := options[int(buf[0])%len(options)]

	ttl := config.AppConfig.FaceChallengeTTL
	if ttl <= 0 {
		ttl = 120 * time.Second
	}

	s.challengeMu.Lock()
	// Bersihkan token kedaluwarsa
	now := time.Now()
	for k, v := range s.challenges {
		if now.After(v.ExpiresAt) {
			delete(s.challenges, k)
		}
	}
	s.challenges[token] = faceChallengeEntry{
		Challenge: chosen.code,
		ExpiresAt: now.Add(ttl),
	}
	s.challengeMu.Unlock()

	return &dto.FaceChallengeResponse{
		ChallengeToken: token,
		Challenge:      chosen.code,
		Instruction:    chosen.instruction,
		ExpiresInSec:   int(ttl.Seconds()),
	}, nil
}

func (s *FaceAuthService) consumeChallenge(token string) string {
	token = strings.TrimSpace(token)
	if token == "" {
		return "none"
	}
	s.challengeMu.Lock()
	defer s.challengeMu.Unlock()
	entry, ok := s.challenges[token]
	if !ok {
		return "none"
	}
	delete(s.challenges, token)
	if time.Now().After(entry.ExpiresAt) {
		return "none"
	}
	return entry.Challenge
}

// GetStatus mengembalikan status pendaftaran wajah pengguna saat ini
func (s *FaceAuthService) GetStatus(userID uint) (*dto.FaceStatusResponse, *ServiceError) {
	bio, err := s.faceRepo.FindBiometricByUserID(userID)
	if err != nil {
		return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal memuat status biometrik"}
	}
	if bio == nil {
		return &dto.FaceStatusResponse{Enrolled: false, IsActive: false}, nil
	}
	return &dto.FaceStatusResponse{
		Enrolled:       true,
		IsActive:       bio.IsActive,
		SampleCount:    bio.SampleCount,
		ConsentGivenAt: &bio.ConsentGivenAt,
		ConsentVersion: bio.ConsentVersion,
		LastVerifiedAt: bio.LastVerifiedAt,
		LockedUntil:    bio.LockedUntil,
	}, nil
}

// EnrollFace mendaftarkan atau memperbarui template wajah terenkripsi milik user yang sudah login
func (s *FaceAuthService) EnrollFace(userID uint, req dto.FaceEnrollRequest, ip, userAgent string) (*dto.FaceStatusResponse, *ServiceError) {
	if !req.ConsentAccepted {
		return nil, &ServiceError{
			StatusCode: http.StatusUnprocessableEntity,
			Message:    "Persetujuan penggunaan data biometrik (UU PDP) wajib disetujui sebelum mendaftarkan wajah.",
		}
	}

	user, err := s.authRepo.FindUserByID(userID)
	if err != nil || user == nil {
		return nil, &ServiceError{StatusCode: http.StatusNotFound, Message: "Pengguna tidak ditemukan"}
	}
	if !user.IsActive || !user.IsEmailVerified {
		return nil, &ServiceError{StatusCode: http.StatusForbidden, Message: "Akun belum aktif atau email belum terverifikasi"}
	}

	extractRes, err := s.sidecar.Extract(req.Images, "enroll", "none")
	if err != nil {
		log.Printf("[FaceAuth] sidecar Extract error (enroll): %v", err)
		s.logAction(&user.ID, user.Email, "enroll", "failed", 0, false, err.Error(), ip, userAgent)
		return nil, &ServiceError{StatusCode: http.StatusServiceUnavailable, Message: "Layanan pengenalan wajah sedang tidak tersedia. Pastikan face_service aktif."}
	}
	if !extractRes.Ok || !extractRes.LivenessPassed || len(extractRes.Embedding) == 0 {
		s.logAction(&user.ID, user.Email, "enroll", "failed", 0, extractRes.LivenessPassed, extractRes.Message, ip, userAgent)
		return nil, &ServiceError{StatusCode: http.StatusUnprocessableEntity, Message: extractRes.Message}
	}

	encrypted, err := utils.EncryptEmbedding(extractRes.Embedding, config.AppConfig.BiometricEncryptionKey)
	if err != nil {
		return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal mengenkripsi template biometrik"}
	}

	consentVer := strings.TrimSpace(req.ConsentVersion)
	if consentVer == "" {
		consentVer = "1.0"
	}

	bio := &model.UserFaceBiometric{
		UserID:             user.ID,
		EncryptedEmbedding: encrypted,
		KeyVersion:         1,
		SampleCount:        extractRes.SampleCount,
		ConsentGivenAt:     time.Now(),
		ConsentVersion:     consentVer,
		IsActive:           true,
		FailedAttempts:     0,
		LockedUntil:        nil,
	}
	if err := s.faceRepo.UpsertBiometric(bio); err != nil {
		return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal menyimpan data biometrik"}
	}

	s.logAction(&user.ID, user.Email, "enroll", "success", extractRes.QualityScore, true, "", ip, userAgent)
	return s.GetStatus(user.ID)
}

// LoginInternalWithFace memverifikasi wajah untuk pengguna internal (1:1 jika email diisi, atau 1:N langsung pindai wajah)
func (s *FaceAuthService) LoginInternalWithFace(req dto.FaceLoginRequest, ip, userAgent string) (*dto.AuthTokenResponse, *ServiceError) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" {
		return s.loginInternalFace1ToN(req, ip, userAgent)
	}

	if !utils.IsInternalEmail(email, config.AppConfig.InternalEmailDomain) {
		return nil, &ServiceError{StatusCode: http.StatusUnauthorized, Message: "Gunakan email internal BPK yang valid."}
	}

	user, err := s.authRepo.FindUserByEmail(email)
	if err != nil {
		return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Terjadi kesalahan pada server"}
	}
	if user == nil || user.UserType != model.UserTypeInternal {
		s.logAction(nil, email, "login", "failed", 0, false, "akun internal tidak ditemukan", ip, userAgent)
		return nil, &ServiceError{StatusCode: http.StatusUnauthorized, Message: "Akun tidak ditemukan atau belum terdaftar wajah."}
	}
	if !user.IsActive {
		return nil, &ServiceError{StatusCode: http.StatusForbidden, Message: "Akun Anda sedang dinonaktifkan. Hubungi pustakawan admin."}
	}
	if !user.IsEmailVerified {
		return nil, &ServiceError{StatusCode: http.StatusForbidden, Message: "Email belum diverifikasi. Silakan login setelah verifikasi email."}
	}

	bio, err := s.faceRepo.FindBiometricByUserID(user.ID)
	if err != nil {
		return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal memeriksa data biometrik"}
	}
	if bio == nil || !bio.IsActive {
		return nil, &ServiceError{
			StatusCode: http.StatusNotFound,
			Message:    "Wajah belum didaftarkan untuk akun ini. Silakan login menggunakan email & password terlebih dahulu.",
		}
	}

	// Cek apakah login wajah sedang terkunci sementara
	if bio.LockedUntil != nil && time.Now().Before(*bio.LockedUntil) {
		minsLeft := int(math.Ceil(time.Until(*bio.LockedUntil).Minutes()))
		s.logAction(&user.ID, user.Email, "login", "failed", 0, false, "akun biometrik terkunci sementara", ip, userAgent)
		return nil, &ServiceError{
			StatusCode: http.StatusTooManyRequests,
			Message:    fmt.Sprintf("Login wajah dikunci sementara karena percobaan gagal berulang. Coba lagi dalam %d menit atau gunakan password.", minsLeft),
		}
	}

	challenge := s.consumeChallenge(req.ChallengeToken)
	extractRes, err := s.sidecar.Extract(req.Images, "verify", challenge)
	if err != nil {
		log.Printf("[FaceAuth] sidecar Extract error (login): %v", err)
		return nil, &ServiceError{
			StatusCode: http.StatusServiceUnavailable,
			Message:    "Layanan pengenalan wajah sedang tidak tersedia. Silakan login menggunakan password.",
		}
	}

	if !extractRes.Ok {
		// Jika liveness gagal (indikasi spoofing), catat sebagai percobaan gagal; jika sekadar kualitas/tidak terdeteksi, kembalikan 422
		if !extractRes.LivenessPassed && strings.Contains(strings.ToLower(extractRes.Message), "liveness") ||
			strings.Contains(strings.ToLower(extractRes.Message), "statis") ||
			strings.Contains(strings.ToLower(extractRes.Message), "layar") {
			s.handleFailedAttempt(user, 0, false, extractRes.Message, ip, userAgent)
			return nil, &ServiceError{StatusCode: http.StatusUnauthorized, Message: extractRes.Message}
		}
		s.logAction(&user.ID, user.Email, "login", "failed", 0, extractRes.LivenessPassed, extractRes.Message, ip, userAgent)
		return nil, &ServiceError{StatusCode: http.StatusUnprocessableEntity, Message: extractRes.Message}
	}

	storedEmbedding, err := utils.DecryptEmbedding(bio.EncryptedEmbedding, config.AppConfig.BiometricEncryptionKey)
	if err != nil {
		return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal memproses data biometrik tersimpan"}
	}

	similarity, err := utils.CosineSimilarity(extractRes.Embedding, storedEmbedding)
	if err != nil {
		return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal membandingkan fitur wajah"}
	}

	threshold := config.AppConfig.FaceMatchThreshold
	if threshold <= 0 {
		threshold = 0.45
	}

	if similarity < threshold {
		lockedNow := s.handleFailedAttempt(user, similarity, extractRes.LivenessPassed, "wajah tidak cocok", ip, userAgent)
		if lockedNow {
			return nil, &ServiceError{
				StatusCode: http.StatusTooManyRequests,
				Message:    "Wajah tidak cocok terlalu banyak kali. Login wajah dikunci sementara, silakan gunakan email & password.",
			}
		}
		return nil, &ServiceError{
			StatusCode: http.StatusUnauthorized,
			Message:    "Wajah tidak dikenali atau tidak cocok dengan akun. Pastikan pencahayaan cukup atau gunakan password.",
		}
	}

	_ = s.faceRepo.ResetFailedAttemptsAndMarkVerified(user.ID)
	s.logAction(&user.ID, user.Email, "login", "success", similarity, true, "", ip, userAgent)
	s.authService.RecordLoginAttendance(user, "face_recognition")
	return s.authService.IssueTokenPair(user)
}

// loginInternalFace1ToN mengidentifikasi pengguna internal langsung dari wajah tanpa perlu mengetik email
func (s *FaceAuthService) loginInternalFace1ToN(req dto.FaceLoginRequest, ip, userAgent string) (*dto.AuthTokenResponse, *ServiceError) {
	bios, err := s.faceRepo.FindAllActiveInternalBiometrics()
	if err != nil {
		return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal memuat data biometrik"}
	}
	if len(bios) == 0 {
		return nil, &ServiceError{
			StatusCode: http.StatusNotFound,
			Message:    "Belum ada akun internal yang mendaftarkan wajah. Silakan login dengan email & password lalu daftarkan wajah Anda.",
		}
	}

	challenge := s.consumeChallenge(req.ChallengeToken)
	extractRes, err := s.sidecar.Extract(req.Images, "verify", challenge)
	if err != nil {
		log.Printf("[FaceAuth] sidecar Extract error (1:N login): %v", err)
		return nil, &ServiceError{
			StatusCode: http.StatusServiceUnavailable,
			Message:    "Layanan pengenalan wajah sedang tidak tersedia. Silakan login menggunakan password.",
		}
	}

	if !extractRes.Ok {
		if !extractRes.LivenessPassed && (strings.Contains(strings.ToLower(extractRes.Message), "liveness") ||
			strings.Contains(strings.ToLower(extractRes.Message), "statis") ||
			strings.Contains(strings.ToLower(extractRes.Message), "layar")) {
			s.logAction(nil, "", "login", "failed", 0, false, extractRes.Message, ip, userAgent)
			return nil, &ServiceError{StatusCode: http.StatusUnauthorized, Message: extractRes.Message}
		}
		s.logAction(nil, "", "login", "failed", 0, extractRes.LivenessPassed, extractRes.Message, ip, userAgent)
		return nil, &ServiceError{StatusCode: http.StatusUnprocessableEntity, Message: extractRes.Message}
	}

	threshold := config.AppConfig.FaceMatchThreshold
	if threshold <= 0 {
		threshold = 0.45
	}

	var bestBio *model.UserFaceBiometric
	bestScore := -1.0
	now := time.Now()

	for i := range bios {
		bio := &bios[i]
		if bio.LockedUntil != nil && now.Before(*bio.LockedUntil) {
			continue
		}
		storedEmb, decErr := utils.DecryptEmbedding(bio.EncryptedEmbedding, config.AppConfig.BiometricEncryptionKey)
		if decErr != nil {
			continue
		}
		sim, simErr := utils.CosineSimilarity(extractRes.Embedding, storedEmb)
		if simErr != nil {
			continue
		}
		if sim > bestScore {
			bestScore = sim
			bestBio = bio
		}
	}

	if bestBio == nil || bestScore < threshold {
		s.logAction(nil, "", "login", "failed", bestScore, extractRes.LivenessPassed, "wajah tidak dikenali (1:N)", ip, userAgent)
		return nil, &ServiceError{
			StatusCode: http.StatusUnauthorized,
			Message:    "Wajah tidak dikenali atau belum terdaftar. Pastikan pencahayaan cukup atau gunakan email & password.",
		}
	}

	_ = s.faceRepo.ResetFailedAttemptsAndMarkVerified(bestBio.UserID)
	s.logAction(&bestBio.UserID, bestBio.User.Email, "login", "success", bestScore, true, "", ip, userAgent)
	s.authService.RecordLoginAttendance(&bestBio.User, "face_recognition")
	return s.authService.IssueTokenPair(&bestBio.User)
}

// DeleteFace menghapus permanen data biometrik wajah milik user (hak penghapusan UU PDP)
func (s *FaceAuthService) DeleteFace(userID uint, ip, userAgent string) *ServiceError {
	user, _ := s.authRepo.FindUserByID(userID)
	email := ""
	if user != nil {
		email = user.Email
	}

	deleted, err := s.faceRepo.DeleteBiometricByUserID(userID)
	if err != nil {
		return &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal menghapus data biometrik"}
	}
	if deleted == 0 {
		return &ServiceError{StatusCode: http.StatusNotFound, Message: "Data wajah belum terdaftar"}
	}

	s.logAction(&userID, email, "delete", "success", 0, true, "", ip, userAgent)
	return nil
}

func (s *FaceAuthService) handleFailedAttempt(user *model.User, similarity float64, livenessOK bool, reason, ip, userAgent string) bool {
	maxAttempts := config.AppConfig.FaceMaxFailedAttempts
	if maxAttempts <= 0 {
		maxAttempts = 5
	}
	lockDuration := config.AppConfig.FaceLockoutDuration
	if lockDuration <= 0 {
		lockDuration = 15 * time.Minute
	}

	_, lockedUntil, err := s.faceRepo.RecordFailedAttempt(user.ID, maxAttempts, lockDuration)
	s.logAction(&user.ID, user.Email, "login", "failed", similarity, livenessOK, reason, ip, userAgent)

	if err == nil && lockedUntil != nil {
		s.logAction(&user.ID, user.Email, "lockout", "failed", similarity, livenessOK, "batas percobaan tercapai", ip, userAgent)
		go func(email, name, r string) {
			_ = utils.SendBiometricAlertEmail(email, name, r)
		}(user.Email, user.Name, reason)
		return true
	}
	return false
}

func (s *FaceAuthService) logAction(userID *uint, email, action, status string, similarity float64, livenessOK bool, reason, ip, userAgent string) {
	_ = s.faceRepo.CreateAuthLog(&model.BiometricAuthLog{
		UserID:          userID,
		Email:           email,
		Action:          action,
		Status:          status,
		SimilarityScore: similarity,
		LivenessPassed:  livenessOK,
		FailureReason:   reason,
		IPAddress:       ip,
		UserAgent:       userAgent,
	})
}

