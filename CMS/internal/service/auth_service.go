package service

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"CMS/config"
	"CMS/internal/dto"
	"CMS/internal/model"
	"CMS/internal/repository"
	"CMS/internal/utils"
)

// ServiceError merepresentasikan error terstruktur dari layer service beserta HTTP status code
type ServiceError struct {
	StatusCode int
	Message    string
	Errors     interface{}
}

func (e *ServiceError) Error() string {
	return e.Message
}

// AuthService menangani seluruh logika bisnis autentikasi internal, eksternal, dan token
type AuthService struct {
	repo *repository.AuthRepository
}

// NewAuthService membuat instance AuthService baru
func NewAuthService(repo *repository.AuthRepository) *AuthService {
	return &AuthService{repo: repo}
}

// RegisterInternal mendaftarkan pegawai internal BPK dengan validasi domain khusus dan verifikasi email
func (s *AuthService) RegisterInternal(req dto.InternalRegisterRequest) (*model.User, string, *ServiceError) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	allowedDomain := config.AppConfig.InternalEmailDomain

	if !utils.ValidateEmailFormat(email) {
		return nil, "", &ServiceError{
			StatusCode: http.StatusUnprocessableEntity,
			Message:    "Format email tidak valid",
			Errors:     []string{"Masukkan alamat email yang valid"},
		}
	}

	if !utils.IsInternalEmail(email, allowedDomain) {
		return nil, "", &ServiceError{
			StatusCode: http.StatusUnprocessableEntity,
			Message:    fmt.Sprintf("Registrasi internal ditolak: email wajib menggunakan domain resmi %s", allowedDomain),
			Errors:     []string{fmt.Sprintf("Gunakan email dinas berakhiran %s", allowedDomain)},
		}
	}

	hashedPwd, svcErr := s.validateAndHashRegistration(email, req.Password, req.ConfirmPassword)
	if svcErr != nil {
		return nil, "", svcErr
	}

	user := &model.User{
		Name:            strings.TrimSpace(req.FullName),
		Email:           email,
		NipKtp:          strings.TrimSpace(req.NIP),
		Password:        hashedPwd,
		Role:            model.UserTypeInternal,
		UserType:        model.UserTypeInternal,
		UnitKerja:       strings.TrimSpace(req.UnitKerja),
		Institution:     "BPK RI Perwakilan Provinsi Lampung",
		IsEmailVerified: false,
		IsActive:        true,
	}

	if err := s.repo.CreateUser(user); err != nil {
		log.Printf("[AuthService] RegisterInternal CreateUser error: %v", err)
		return nil, "", &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal menyimpan akun pengguna"}
	}

	devVerifyURL, err := s.sendVerificationToken(user, "/api/v1/internal/verify-email")
	if err != nil {
		return nil, "", &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Akun dibuat, namun gagal mengirim email verifikasi"}
	}

	return user, devVerifyURL, nil
}

// RegisterExternal mendaftarkan pengguna eksternal (publik) dengan domain email bebas dan verifikasi email
func (s *AuthService) RegisterExternal(req dto.ExternalRegisterRequest) (*model.User, string, *ServiceError) {
	email := strings.ToLower(strings.TrimSpace(req.Email))

	if !utils.ValidateEmailFormat(email) {
		return nil, "", &ServiceError{
			StatusCode: http.StatusUnprocessableEntity,
			Message:    "Format email tidak valid",
			Errors:     []string{"Masukkan alamat email yang valid"},
		}
	}

	hashedPwd, svcErr := s.validateAndHashRegistration(email, req.Password, req.ConfirmPassword)
	if svcErr != nil {
		return nil, "", svcErr
	}

	user := &model.User{
		Name:            strings.TrimSpace(req.FullName),
		Email:           email,
		Password:        hashedPwd,
		Role:            model.UserTypeExternal,
		UserType:        model.UserTypeExternal,
		WhatsApp:        strings.TrimSpace(req.Phone),
		IsEmailVerified: false,
		IsActive:        true,
	}

	if err := s.repo.CreateUser(user); err != nil {
		log.Printf("[AuthService] RegisterExternal CreateUser error: %v", err)
		errMsg := err.Error()
		// Deteksi kemungkinan constraint violation (mis. nip_ktp kosong bentrok atau email duplikat)
		if strings.Contains(errMsg, "duplicate") || strings.Contains(errMsg, "UNIQUE") || strings.Contains(errMsg, "uni_") || strings.Contains(errMsg, "idx_") {
			return nil, "", &ServiceError{StatusCode: http.StatusConflict, Message: "Data akun sudah ada atau terjadi bentrok data di database. Coba gunakan email berbeda."}
		}
		return nil, "", &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal menyimpan akun pengguna: " + errMsg}
	}

	devVerifyURL, err := s.sendVerificationToken(user, "/api/v1/external/verify-email")
	if err != nil {
		return nil, "", &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Akun dibuat, namun gagal mengirim email verifikasi"}
	}

	return user, devVerifyURL, nil
}

// validateAndHashRegistration memvalidasi kecocokan/kekuatan password, duplikasi email, lalu menghasilkan hash bcrypt
func (s *AuthService) validateAndHashRegistration(email, password, confirmPassword string) (string, *ServiceError) {
	if password != confirmPassword {
		return "", &ServiceError{
			StatusCode: http.StatusUnprocessableEntity,
			Message:    "Password dan konfirmasi password tidak cocok",
			Errors:     []string{"Konfirmasi password harus sama dengan password"},
		}
	}

	if pwdErrs := utils.ValidatePasswordStrength(password); len(pwdErrs) > 0 {
		return "", &ServiceError{
			StatusCode: http.StatusUnprocessableEntity,
			Message:    "Password tidak memenuhi syarat keamanan",
			Errors:     pwdErrs,
		}
	}

	existing, err := s.repo.FindUserByEmail(email)
	if err != nil {
		return "", &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Terjadi kesalahan pada server"}
	}
	if existing != nil {
		return "", &ServiceError{
			StatusCode: http.StatusConflict,
			Message:    "Email sudah terdaftar",
		}
	}

	hashedPwd, err := utils.HashPassword(password)
	if err != nil {
		return "", &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal memproses kata sandi"}
	}
	return hashedPwd, nil
}

// LoginInternal mengautentikasi pegawai internal BPK (hanya email + password, wajib terverifikasi)
func (s *AuthService) LoginInternal(req dto.InternalLoginRequest) (*dto.AuthTokenResponse, *ServiceError) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	allowedDomain := config.AppConfig.InternalEmailDomain

	// Pesan error generik untuk mencegah enumerasi akun
	const invalidCredMsg = "Email atau password salah"

	if !utils.IsInternalEmail(email, allowedDomain) {
		return nil, &ServiceError{StatusCode: http.StatusUnauthorized, Message: invalidCredMsg}
	}

	user, err := s.repo.FindUserByEmail(email)
	if err != nil {
		return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Terjadi kesalahan pada server"}
	}
	if user == nil || user.UserType != model.UserTypeInternal || !utils.CheckPassword(req.Password, user.Password) {
		return nil, &ServiceError{StatusCode: http.StatusUnauthorized, Message: invalidCredMsg}
	}

	if !user.IsActive {
		return nil, &ServiceError{StatusCode: http.StatusForbidden, Message: "Akun Anda sedang dinonaktifkan. Hubungi pustakawan admin."}
	}

	if !user.IsEmailVerified {
		return nil, &ServiceError{StatusCode: http.StatusForbidden, Message: "Email belum diverifikasi. Silakan cek kotak masuk email Anda."}
	}

	s.RecordLoginAttendance(user, "manual")
	return s.issueTokenPair(user)
}

// LoginExternal mengautentikasi pengguna eksternal (publik) via email + password
func (s *AuthService) LoginExternal(req dto.ExternalLoginRequest) (*dto.AuthTokenResponse, *ServiceError) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	const invalidCredMsg = "Email atau password salah"

	if !utils.ValidateEmailFormat(email) {
		return nil, &ServiceError{StatusCode: http.StatusUnauthorized, Message: invalidCredMsg}
	}

	user, err := s.repo.FindUserByEmail(email)
	if err != nil {
		return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Terjadi kesalahan pada server"}
	}
	if user == nil || user.UserType != model.UserTypeExternal || !utils.CheckPassword(req.Password, user.Password) {
		return nil, &ServiceError{StatusCode: http.StatusUnauthorized, Message: invalidCredMsg}
	}

	if !user.IsActive {
		return nil, &ServiceError{StatusCode: http.StatusForbidden, Message: "Akun Anda sedang dinonaktifkan. Hubungi pustakawan admin."}
	}

	if !user.IsEmailVerified {
		return nil, &ServiceError{StatusCode: http.StatusForbidden, Message: "Email belum diverifikasi. Silakan cek kotak masuk email Anda."}
	}

	s.RecordLoginAttendance(user, "manual")
	return s.issueTokenPair(user)
}

// RecordLoginAttendance mencatat kehadiran pemustaka secara otomatis ke tabel attendances saat login berhasil
func (s *AuthService) RecordLoginAttendance(user *model.User, verificationMethod string) {
	if config.DB == nil || user == nil {
		return
	}

	visitorType := "external"
	institution := strings.TrimSpace(user.Institution)
	if user.UserType == model.UserTypeInternal {
		visitorType = "internal"
		institution = strings.TrimSpace(user.UnitKerja)
		if institution == "" {
			institution = "BPK RI Perwakilan Lampung"
		}
	} else if institution == "" {
		institution = "Umum"
	}

	gateLocation := "Portal LION - Login Email"
	if verificationMethod == "face_recognition" {
		gateLocation = "Portal LION - Login Wajah"
	}

	uid := user.ID
	att := model.Attendance{
		UserID:             &uid,
		VisitorName:        user.Name,
		VisitorType:        visitorType,
		NipNik:             user.NipKtp,
		Institution:        institution,
		VerificationMethod: verificationMethod,
		GateLocation:       gateLocation,
		CheckinTime:        time.Now(),
	}
	_ = config.DB.Create(&att).Error
}

// VerifyEmail memvalidasi token verifikasi email dan mengaktifkan status verifikasi user
func (s *AuthService) VerifyEmail(rawToken, expectedUserType string) *ServiceError {
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" {
		return &ServiceError{StatusCode: http.StatusBadRequest, Message: "Token verifikasi wajib disertakan"}
	}

	tokenHash := utils.HashToken(rawToken)
	tokenRecord, err := s.repo.FindValidEmailVerificationToken(tokenHash)
	if err != nil {
		return &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Terjadi kesalahan pada server"}
	}
	if tokenRecord == nil {
		return &ServiceError{StatusCode: http.StatusBadRequest, Message: "Token verifikasi tidak valid atau sudah kedaluwarsa"}
	}

	user, err := s.repo.FindUserByID(tokenRecord.UserID)
	if err != nil || user == nil {
		return &ServiceError{StatusCode: http.StatusBadRequest, Message: "Pengguna tidak ditemukan"}
	}
	if expectedUserType != "" && user.UserType != expectedUserType {
		return &ServiceError{StatusCode: http.StatusForbidden, Message: "Token verifikasi tidak sesuai dengan tipe akun"}
	}

	if err := s.repo.VerifyUserEmailTx(tokenRecord.ID, user.ID); err != nil {
		return &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal memverifikasi email"}
	}
	return nil
}

// ResendVerification mengirim ulang tautan verifikasi email untuk akun yang belum terverifikasi
func (s *AuthService) ResendVerification(req dto.ResendVerificationRequest) (string, *ServiceError) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !utils.ValidateEmailFormat(email) {
		return "", &ServiceError{
			StatusCode: http.StatusUnprocessableEntity,
			Message:    "Format email tidak valid",
		}
	}

	user, err := s.repo.FindUserByEmail(email)
	if err != nil {
		return "", &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Terjadi kesalahan pada server"}
	}
	if user == nil || !user.IsActive {
		// Jangan membocorkan apakah email terdaftar atau tidak
		return "", nil
	}
	if req.UserType != "" && user.UserType != req.UserType {
		return "", nil
	}
	if user.IsEmailVerified {
		return "", &ServiceError{
			StatusCode: http.StatusBadRequest,
			Message:    "Email sudah diverifikasi. Silakan langsung masuk.",
		}
	}

	endpointPath := "/api/v1/external/verify-email"
	if user.UserType == model.UserTypeInternal {
		endpointPath = "/api/v1/internal/verify-email"
	}

	devVerifyURL, err := s.sendVerificationToken(user, endpointPath)
	if err != nil {
		log.Printf("[AuthService] ResendVerification sendVerificationToken error: %v", err)
		var errDetails []string
		if config.AppConfig.AppEnv == "development" {
			errDetails = []string{err.Error()}
		}
		return "", &ServiceError{
			StatusCode: http.StatusInternalServerError,
			Message:    "Gagal mengirim ulang email verifikasi",
			Errors:     errDetails,
		}
	}
	return devVerifyURL, nil
}

// RefreshAccessToken memvalidasi refresh token dan melakukan rotasi token
func (s *AuthService) RefreshAccessToken(rawRefreshToken string) (*dto.AuthTokenResponse, *ServiceError) {
	claims, err := utils.ParseRefreshToken(rawRefreshToken)
	if err != nil {
		return nil, &ServiceError{StatusCode: http.StatusUnauthorized, Message: "Refresh token tidak valid atau kedaluwarsa"}
	}

	oldHash := utils.HashToken(rawRefreshToken)
	storedToken, err := s.repo.FindValidRefreshToken(oldHash)
	if err != nil {
		return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Terjadi kesalahan pada server"}
	}
	if storedToken == nil {
		return nil, &ServiceError{StatusCode: http.StatusUnauthorized, Message: "Refresh token sudah dicabut atau kedaluwarsa"}
	}

	user, err := s.repo.FindUserByID(claims.UserID)
	if err != nil || user == nil || !user.IsActive {
		return nil, &ServiceError{StatusCode: http.StatusUnauthorized, Message: "Akun pengguna tidak aktif atau tidak ditemukan"}
	}

	accessToken, err := utils.GenerateAccessToken(user)
	if err != nil {
		return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal membuat access token"}
	}

	newRefresh, expiresAt, err := utils.GenerateRefreshToken(user)
	if err != nil {
		return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal membuat refresh token"}
	}

	newRecord := &model.RefreshToken{
		UserID:    user.ID,
		TokenHash: utils.HashToken(newRefresh),
		ExpiresAt: expiresAt,
	}
	if err := s.repo.RotateRefreshTokenTx(oldHash, newRecord); err != nil {
		return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal memperbarui sesi refresh token"}
	}

	return &dto.AuthTokenResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefresh,
		TokenType:    "Bearer",
		ExpiresIn:    int64(config.AppConfig.JWTAccessTTL.Seconds()),
		User:         user,
	}, nil
}

// Logout mencabut (revoke) refresh token dari database
func (s *AuthService) Logout(rawRefreshToken string) *ServiceError {
	if strings.TrimSpace(rawRefreshToken) == "" {
		return &ServiceError{StatusCode: http.StatusBadRequest, Message: "Refresh token wajib disertakan"}
	}
	tokenHash := utils.HashToken(rawRefreshToken)
	if err := s.repo.RevokeRefreshToken(tokenHash); err != nil {
		return &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal memproses logout"}
	}
	return nil
}

// ForgotPassword membuat token reset password dan mengirim email tanpa membocorkan keberadaan akun
func (s *AuthService) ForgotPassword(email string) *ServiceError {
	normEmail := strings.ToLower(strings.TrimSpace(email))
	if !utils.ValidateEmailFormat(normEmail) {
		return &ServiceError{StatusCode: http.StatusUnprocessableEntity, Message: "Format email tidak valid"}
	}

	user, err := s.repo.FindUserByEmail(normEmail)
	if err != nil {
		return &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Terjadi kesalahan pada server"}
	}
	if user == nil || !user.IsActive {
		// Tetap kembalikan nil agar tidak membocorkan apakah email terdaftar
		return nil
	}

	rawToken, tokenHash, err := utils.GenerateRandomToken(32)
	if err != nil {
		return &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal membuat token reset password"}
	}

	resetRecord := &model.PasswordResetToken{
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().Add(config.AppConfig.PasswordResetTTL),
	}
	if err := s.repo.CreatePasswordResetToken(resetRecord); err != nil {
		return &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal menyimpan token reset password"}
	}

	resetURL := fmt.Sprintf("%s/reset-password?token=%s", config.AppConfig.FrontendURL, rawToken)
	_ = utils.SendPasswordResetEmail(user.Email, user.Name, resetURL)
	return nil
}

// ResetPassword memvalidasi token reset dan memperbarui kata sandi pengguna
func (s *AuthService) ResetPassword(req dto.ResetPasswordRequest) *ServiceError {
	if req.Password != req.ConfirmPassword {
		return &ServiceError{
			StatusCode: http.StatusUnprocessableEntity,
			Message:    "Password dan konfirmasi password tidak cocok",
			Errors:     []string{"Konfirmasi password harus sama dengan password"},
		}
	}
	if pwdErrs := utils.ValidatePasswordStrength(req.Password); len(pwdErrs) > 0 {
		return &ServiceError{
			StatusCode: http.StatusUnprocessableEntity,
			Message:    "Password tidak memenuhi syarat keamanan",
			Errors:     pwdErrs,
		}
	}

	tokenHash := utils.HashToken(strings.TrimSpace(req.Token))
	resetRecord, err := s.repo.FindValidPasswordResetToken(tokenHash)
	if err != nil {
		return &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Terjadi kesalahan pada server"}
	}
	if resetRecord == nil {
		return &ServiceError{StatusCode: http.StatusBadRequest, Message: "Token reset password tidak valid atau sudah kedaluwarsa"}
	}

	hashedPwd, err := utils.HashPassword(req.Password)
	if err != nil {
		return &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal memproses kata sandi"}
	}

	if err := s.repo.ResetPasswordTx(resetRecord.ID, resetRecord.UserID, hashedPwd); err != nil {
		return &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal mengatur ulang kata sandi"}
	}
	return nil
}

// GetProfile mengambil data profil pengguna aktif berdasarkan ID
func (s *AuthService) GetProfile(userID uint) (*model.User, *ServiceError) {
	user, err := s.repo.FindUserByID(userID)
	if err != nil {
		return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Terjadi kesalahan pada server"}
	}
	if user == nil {
		return nil, &ServiceError{StatusCode: http.StatusNotFound, Message: "Pengguna tidak ditemukan"}
	}
	return user, nil
}

func (s *AuthService) sendVerificationToken(user *model.User, endpointPath string) (string, error) {
	rawToken, tokenHash, err := utils.GenerateRandomToken(32)
	if err != nil {
		return "", err
	}

	tokenRecord := &model.EmailVerificationToken{
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().Add(config.AppConfig.EmailVerificationTTL),
	}
	if err := s.repo.CreateEmailVerificationToken(tokenRecord); err != nil {
		return "", err
	}

	verifyURL := fmt.Sprintf("%s%s?token=%s", config.AppConfig.AppBaseURL, endpointPath, rawToken)
	if err := utils.SendVerificationEmail(user.Email, user.Name, verifyURL); err != nil {
		return "", err
	}
	if config.AppConfig.AppEnv == "development" && utils.IsMailerDevMode() {
		return verifyURL, nil
	}
	return "", nil
}

// IssueTokenPair menerbitkan access token dan refresh token JWT untuk user terautentikasi
func (s *AuthService) IssueTokenPair(user *model.User) (*dto.AuthTokenResponse, *ServiceError) {
	return s.issueTokenPair(user)
}

func (s *AuthService) issueTokenPair(user *model.User) (*dto.AuthTokenResponse, *ServiceError) {
	accessToken, err := utils.GenerateAccessToken(user)
	if err != nil {
		return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal membuat access token"}
	}

	refreshToken, expiresAt, err := utils.GenerateRefreshToken(user)
	if err != nil {
		return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal membuat refresh token"}
	}

	record := &model.RefreshToken{
		UserID:    user.ID,
		TokenHash: utils.HashToken(refreshToken),
		ExpiresAt: expiresAt,
	}
	if err := s.repo.CreateRefreshToken(record); err != nil {
		return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal menyimpan sesi refresh token"}
	}

	return &dto.AuthTokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(config.AppConfig.JWTAccessTTL.Seconds()),
		User:         user,
	}, nil
}

