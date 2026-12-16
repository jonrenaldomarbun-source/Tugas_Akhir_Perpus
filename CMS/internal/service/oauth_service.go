package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"CMS/config"
	"CMS/internal/dto"
	"CMS/internal/model"
	"CMS/internal/repository"
	"CMS/internal/utils"

	"golang.org/x/oauth2"
)

var (
	googleOAuthEndpoint = oauth2.Endpoint{
		AuthURL:  "https://accounts.google.com/o/oauth2/v2/auth",
		TokenURL: "https://oauth2.googleapis.com/token",
	}
	facebookOAuthEndpoint = oauth2.Endpoint{
		AuthURL:  "https://www.facebook.com/v18.0/dialog/oauth",
		TokenURL: "https://graph.facebook.com/v18.0/oauth/access_token",
	}
)

// OAuthUserInfo menyimpan profil standar yang diambil dari provider Google atau Facebook
type OAuthUserInfo struct {
	Provider       string
	ProviderUserID string
	Email          string
	FullName       string
}

// oauthStateStore menyimpan state CSRF sementara di memori dengan masa berlaku 10 menit (one-time use)
type oauthStateEntry struct {
	expiresAt time.Time
	pollToken string
}

type oauthStateStore struct {
	mu     sync.Mutex
	states map[string]oauthStateEntry
}

func newOAuthStateStore() *oauthStateStore {
	return &oauthStateStore{
		states: make(map[string]oauthStateEntry),
	}
}

func (s *oauthStateStore) issue(pollToken string) (string, error) {
	raw, _, err := utils.GenerateRandomToken(24)
	if err != nil {
		return "", err
	}
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	// Bersihkan state yang sudah kedaluwarsa agar memori tetap ringan
	for k, entry := range s.states {
		if now.After(entry.expiresAt) {
			delete(s.states, k)
		}
	}
	s.states[raw] = oauthStateEntry{
		expiresAt: now.Add(10 * time.Minute),
		pollToken: pollToken,
	}
	return raw, nil
}

func (s *oauthStateStore) verifyAndConsume(state string) (bool, string) {
	if strings.TrimSpace(state) == "" {
		return false, ""
	}
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, exists := s.states[state]
	if !exists {
		return false, ""
	}
	delete(s.states, state) // One-time use untuk mencegah replay attack
	return now.Before(entry.expiresAt), entry.pollToken
}

type oauthPollEntry struct {
	status    string // "pending" | "completed" | "failed"
	message   string
	auth      *dto.AuthTokenResponse
	expiresAt time.Time
}

type oauthPollStore struct {
	mu      sync.Mutex
	entries map[string]oauthPollEntry
}

func newOAuthPollStore() *oauthPollStore {
	return &oauthPollStore{
		entries: make(map[string]oauthPollEntry),
	}
}

func (p *oauthPollStore) create() (string, error) {
	raw, _, err := utils.GenerateRandomToken(24)
	if err != nil {
		return "", err
	}
	now := time.Now()
	p.mu.Lock()
	defer p.mu.Unlock()
	for k, v := range p.entries {
		if now.After(v.expiresAt) {
			delete(p.entries, k)
		}
	}
	p.entries[raw] = oauthPollEntry{
		status:    "pending",
		expiresAt: now.Add(10 * time.Minute),
	}
	return raw, nil
}

func (p *oauthPollStore) complete(token string, auth *dto.AuthTokenResponse) {
	if token == "" {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.entries[token] = oauthPollEntry{
		status:    "completed",
		auth:      auth,
		expiresAt: time.Now().Add(5 * time.Minute),
	}
}

func (p *oauthPollStore) fail(token, msg string) {
	if token == "" {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.entries[token] = oauthPollEntry{
		status:    "failed",
		message:   msg,
		expiresAt: time.Now().Add(5 * time.Minute),
	}
}

func (p *oauthPollStore) poll(token string) (string, *dto.AuthTokenResponse, string) {
	token = strings.TrimSpace(token)
	if token == "" {
		return "expired", nil, "Token sesi OAuth tidak ditemukan"
	}
	now := time.Now()
	p.mu.Lock()
	defer p.mu.Unlock()
	entry, exists := p.entries[token]
	if !exists || now.After(entry.expiresAt) {
		delete(p.entries, token)
		return "expired", nil, "Sesi login OAuth telah kedaluwarsa"
	}
	if entry.status == "pending" {
		return "pending", nil, ""
	}
	// One-time read setelah selesai/gagal agar token tidak diambil ulang
	delete(p.entries, token)
	return entry.status, entry.auth, entry.message
}

// OAuthService menangani alur OAuth 2.0 Authorization Code Flow untuk Google & Facebook (khusus pengguna eksternal)
type OAuthService struct {
	repo        *repository.AuthRepository
	authService *AuthService
	stateStore  *oauthStateStore
	pollStore   *oauthPollStore
}

// NewOAuthService membuat instance OAuthService baru
func NewOAuthService(repo *repository.AuthRepository, authService *AuthService) *OAuthService {
	return &OAuthService{
		repo:        repo,
		authService: authService,
		stateStore:  newOAuthStateStore(),
		pollStore:   newOAuthPollStore(),
	}
}

func isPlaceholderCredential(val string) bool {
	trimmed := strings.TrimSpace(val)
	return trimmed == "" || strings.HasPrefix(trimmed, "your_")
}

// GetProviderStatus mengembalikan status apakah Google & Facebook OAuth sudah dikonfigurasi di .env
func (s *OAuthService) GetProviderStatus() map[string]bool {
	cfg := config.AppConfig
	return map[string]bool{
		"google":   !isPlaceholderCredential(cfg.GoogleClientID) && !isPlaceholderCredential(cfg.GoogleClientSecret),
		"facebook": !isPlaceholderCredential(cfg.FacebookClientID) && !isPlaceholderCredential(cfg.FacebookClientSecret),
	}
}

func (s *OAuthService) googleConfig() (*oauth2.Config, *ServiceError) {
	cfg := config.AppConfig
	if isPlaceholderCredential(cfg.GoogleClientID) || isPlaceholderCredential(cfg.GoogleClientSecret) {
		return nil, &ServiceError{
			StatusCode: http.StatusServiceUnavailable,
			Message:    "Konfigurasi OAuth Google belum diisi di cms/.env (masih kosong atau placeholder). Isi GOOGLE_CLIENT_ID & GOOGLE_CLIENT_SECRET dari Google Cloud Console.",
		}
	}
	return &oauth2.Config{
		ClientID:     cfg.GoogleClientID,
		ClientSecret: cfg.GoogleClientSecret,
		RedirectURL:  cfg.GoogleRedirectURL,
		Scopes:       []string{"https://www.googleapis.com/auth/userinfo.email", "https://www.googleapis.com/auth/userinfo.profile"},
		Endpoint:     googleOAuthEndpoint,
	}, nil
}

func (s *OAuthService) facebookConfig() (*oauth2.Config, *ServiceError) {
	cfg := config.AppConfig
	if isPlaceholderCredential(cfg.FacebookClientID) || isPlaceholderCredential(cfg.FacebookClientSecret) {
		return nil, &ServiceError{
			StatusCode: http.StatusServiceUnavailable,
			Message:    "Konfigurasi OAuth Facebook belum diisi di cms/.env (masih kosong atau placeholder). Isi FACEBOOK_CLIENT_ID & FACEBOOK_CLIENT_SECRET dari Meta for Developers.",
		}
	}
	return &oauth2.Config{
		ClientID:     cfg.FacebookClientID,
		ClientSecret: cfg.FacebookClientSecret,
		RedirectURL:  cfg.FacebookRedirectURL,
		Scopes:       []string{"email", "public_profile"},
		Endpoint:     facebookOAuthEndpoint,
	}, nil
}

// GetAuthURL menghasilkan URL redirect ke halaman persetujuan Google/Facebook beserta parameter state anti-CSRF
func (s *OAuthService) GetAuthURL(provider string) (string, *ServiceError) {
	oauthCfg, svcErr := s.getProviderConfig(provider)
	if svcErr != nil {
		return "", svcErr
	}

	state, err := s.stateStore.issue("")
	if err != nil {
		return "", &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal membuat state keamanan OAuth"}
	}

	return oauthCfg.AuthCodeURL(state, oauth2.AccessTypeOffline), nil
}

// InitAuth menghasilkan auth_url dan poll_token untuk alur login OAuth dari aplikasi Flutter (Web/Desktop/Mobile)
func (s *OAuthService) InitAuth(provider string) (string, string, *ServiceError) {
	oauthCfg, svcErr := s.getProviderConfig(provider)
	if svcErr != nil {
		return "", "", svcErr
	}

	pollToken, err := s.pollStore.create()
	if err != nil {
		return "", "", &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal membuat sesi polling OAuth"}
	}

	state, err := s.stateStore.issue(pollToken)
	if err != nil {
		return "", "", &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal membuat state keamanan OAuth"}
	}

	return oauthCfg.AuthCodeURL(state, oauth2.AccessTypeOffline), pollToken, nil
}

// PollAuth memeriksa status penyelesaian login OAuth berdasarkan poll_token
func (s *OAuthService) PollAuth(pollToken string) (string, *dto.AuthTokenResponse, string) {
	return s.pollStore.poll(pollToken)
}

// HandleCallback memvalidasi state, menukar authorization code dengan token, mengambil profil, lalu login/register otomatis
func (s *OAuthService) HandleCallback(ctx context.Context, provider, state, code string) (*dto.AuthTokenResponse, *ServiceError) {
	resp, _, svcErr := s.HandleCallbackWithPoll(ctx, provider, state, code)
	return resp, svcErr
}

// HandleCallbackWithPoll sama seperti HandleCallback namun juga menyimpan hasil ke pollStore jika dimulai lewat InitAuth
func (s *OAuthService) HandleCallbackWithPoll(ctx context.Context, provider, state, code string) (*dto.AuthTokenResponse, bool, *ServiceError) {
	valid, pollToken := s.stateStore.verifyAndConsume(state)
	hasPoll := pollToken != ""
	if !valid {
		svcErr := &ServiceError{
			StatusCode: http.StatusBadRequest,
			Message:    "Parameter state OAuth tidak valid atau sudah kedaluwarsa (CSRF check gagal)",
		}
		s.pollStore.fail(pollToken, svcErr.Message)
		return nil, hasPoll, svcErr
	}
	if strings.TrimSpace(code) == "" {
		svcErr := &ServiceError{
			StatusCode: http.StatusBadRequest,
			Message:    "Authorization code OAuth tidak ditemukan",
		}
		s.pollStore.fail(pollToken, svcErr.Message)
		return nil, hasPoll, svcErr
	}

	oauthCfg, svcErr := s.getProviderConfig(provider)
	if svcErr != nil {
		s.pollStore.fail(pollToken, svcErr.Message)
		return nil, hasPoll, svcErr
	}

	token, err := oauthCfg.Exchange(ctx, code)
	if err != nil {
		svcErr := &ServiceError{
			StatusCode: http.StatusUnauthorized,
			Message:    "Gagal menukar authorization code OAuth dengan token",
		}
		s.pollStore.fail(pollToken, svcErr.Message)
		return nil, hasPoll, svcErr
	}

	info, svcErr := s.fetchUserInfo(ctx, provider, oauthCfg, token)
	if svcErr != nil {
		s.pollStore.fail(pollToken, svcErr.Message)
		return nil, hasPoll, svcErr
	}

	resp, svcErr := s.loginOrRegisterOAuthUser(info)
	if svcErr != nil {
		s.pollStore.fail(pollToken, svcErr.Message)
		return nil, hasPoll, svcErr
	}

	s.pollStore.complete(pollToken, resp)
	return resp, hasPoll, nil
}

func (s *OAuthService) getProviderConfig(provider string) (*oauth2.Config, *ServiceError) {
	switch provider {
	case model.OAuthProviderGoogle:
		return s.googleConfig()
	case model.OAuthProviderFacebook:
		return s.facebookConfig()
	default:
		return nil, &ServiceError{StatusCode: http.StatusBadRequest, Message: "Provider OAuth tidak didukung"}
	}
}

func (s *OAuthService) fetchUserInfo(ctx context.Context, provider string, oauthCfg *oauth2.Config, token *oauth2.Token) (*OAuthUserInfo, *ServiceError) {
	client := oauthCfg.Client(ctx, token)

	var endpoint string
	switch provider {
	case model.OAuthProviderGoogle:
		endpoint = "https://www.googleapis.com/oauth2/v2/userinfo"
	case model.OAuthProviderFacebook:
		endpoint = "https://graph.facebook.com/me?fields=id,name,email"
	default:
		return nil, &ServiceError{StatusCode: http.StatusBadRequest, Message: "Provider OAuth tidak didukung"}
	}

	resp, err := client.Get(endpoint)
	if err != nil {
		return nil, &ServiceError{StatusCode: http.StatusBadGateway, Message: fmt.Sprintf("Gagal menghubungi server %s", provider)}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode >= 400 {
		return nil, &ServiceError{StatusCode: http.StatusBadGateway, Message: fmt.Sprintf("Gagal mengambil profil pengguna dari %s", provider)}
	}

	var raw struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal memparsing data profil OAuth"}
	}

	email := strings.ToLower(strings.TrimSpace(raw.Email))
	if raw.ID == "" || !utils.ValidateEmailFormat(email) {
		return nil, &ServiceError{
			StatusCode: http.StatusUnprocessableEntity,
			Message:    fmt.Sprintf("Akun %s tidak memberikan alamat email yang valid", provider),
		}
	}

	fullName := strings.TrimSpace(raw.Name)
	if fullName == "" {
		fullName = strings.Split(email, "@")[0]
	}

	return &OAuthUserInfo{
		Provider:       provider,
		ProviderUserID: raw.ID,
		Email:          email,
		FullName:       fullName,
	}, nil
}

func (s *OAuthService) loginOrRegisterOAuthUser(info *OAuthUserInfo) (*dto.AuthTokenResponse, *ServiceError) {
	// 1. Cek apakah provider_user_id sudah pernah tertaut
	oauthAcc, err := s.repo.FindOAuthAccount(info.Provider, info.ProviderUserID)
	if err != nil {
		return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Terjadi kesalahan pada server"}
	}

	var user *model.User
	if oauthAcc != nil {
		user, err = s.repo.FindUserByID(oauthAcc.UserID)
		if err != nil || user == nil {
			return nil, &ServiceError{StatusCode: http.StatusUnauthorized, Message: "Akun pengguna tidak ditemukan"}
		}
	} else {
		// 2. Jika belum tertaut, cek apakah email sudah terdaftar
		user, err = s.repo.FindUserByEmail(info.Email)
		if err != nil {
			return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Terjadi kesalahan pada server"}
		}

		if user == nil {
			// 3a. Email belum terdaftar -> buat akun eksternal baru otomatis (password kosong, email terverifikasi)
			user = &model.User{
				Name:            info.FullName,
				Email:           info.Email,
				Role:            model.UserTypeExternal,
				UserType:        model.UserTypeExternal,
				IsEmailVerified: true,
				IsActive:        true,
			}
			if err := s.repo.CreateOAuthUserTx(user, info.Provider, info.ProviderUserID); err != nil {
				return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal membuat akun OAuth baru"}
			}
		} else {
			// 3b. Email sudah terdaftar -> pastikan bukan pengguna internal BPK
			if user.UserType == model.UserTypeInternal || user.Role == "admin" || user.Role == "librarian" {
				return nil, &ServiceError{
					StatusCode: http.StatusForbidden,
					Message:    "Akun internal BPK tidak diizinkan login melalui Google/Facebook. Gunakan email dinas dan password.",
				}
			}
			if !user.IsActive {
				return nil, &ServiceError{
					StatusCode: http.StatusForbidden,
					Message:    "Akun Anda sedang dinonaktifkan. Hubungi pustakawan admin.",
				}
			}

			// Hubungkan akun ke provider OAuth ini
			newAcc := &model.OAuthAccount{
				UserID:         user.ID,
				Provider:       info.Provider,
				ProviderUserID: info.ProviderUserID,
			}
			if err := s.repo.CreateOAuthAccount(newAcc); err != nil {
				return nil, &ServiceError{StatusCode: http.StatusInternalServerError, Message: "Gagal menghubungkan akun OAuth"}
			}
			if !user.IsEmailVerified {
				_ = s.repo.MarkUserEmailVerified(user.ID)
				user.IsEmailVerified = true
			}
		}
	}

	if user.UserType == model.UserTypeInternal {
		return nil, &ServiceError{
			StatusCode: http.StatusForbidden,
			Message:    "Akun internal BPK tidak diizinkan login melalui Google/Facebook.",
		}
	}
	if !user.IsActive {
		return nil, &ServiceError{
			StatusCode: http.StatusForbidden,
			Message:    "Akun Anda sedang dinonaktifkan. Hubungi pustakawan admin.",
		}
	}

	s.authService.RecordLoginAttendance(user, "manual")
	return s.authService.issueTokenPair(user)
}
