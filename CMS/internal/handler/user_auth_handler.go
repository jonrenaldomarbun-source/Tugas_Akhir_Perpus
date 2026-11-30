package handler

import (
	"fmt"
	"html"
	"net/http"

	"CMS/internal/dto"
	"CMS/internal/model"
	"CMS/internal/service"

	"github.com/gin-gonic/gin"
)

// UserAuthHandler menangani endpoint autentikasi pengguna Internal, Eksternal, dan Umum
type UserAuthHandler struct {
	authService  *service.AuthService
	oauthService *service.OAuthService
}

// NewUserAuthHandler membuat instance UserAuthHandler baru
func NewUserAuthHandler(authService *service.AuthService, oauthService *service.OAuthService) *UserAuthHandler {
	return &UserAuthHandler{
		authService:  authService,
		oauthService: oauthService,
	}
}

// RegisterInternal menangani POST /api/v1/internal/register
func (h *UserAuthHandler) RegisterInternal(c *gin.Context) {
	var req dto.InternalRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.Error(c, http.StatusBadRequest, "Data registrasi tidak lengkap atau tidak valid", err.Error())
		return
	}

	user, devVerifyURL, svcErr := h.authService.RegisterInternal(req)
	if svcErr != nil {
		dto.Error(c, svcErr.StatusCode, svcErr.Message, svcErr.Errors)
		return
	}

	respData := gin.H{"user": user}
	if devVerifyURL != "" {
		respData["dev_verify_url"] = devVerifyURL
	}
	dto.Success(c, http.StatusCreated, "Registrasi internal berhasil. Silakan cek email dinas Anda untuk verifikasi.", respData)
}

// LoginInternal menangani POST /api/v1/internal/login
func (h *UserAuthHandler) LoginInternal(c *gin.Context) {
	var req dto.InternalLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.Error(c, http.StatusBadRequest, "Email dan password wajib diisi", err.Error())
		return
	}

	resp, svcErr := h.authService.LoginInternal(req)
	if svcErr != nil {
		dto.Error(c, svcErr.StatusCode, svcErr.Message, svcErr.Errors)
		return
	}

	dto.Success(c, http.StatusOK, "Login internal berhasil", resp)
}

// VerifyInternalEmail menangani GET /api/v1/internal/verify-email?token=...
func (h *UserAuthHandler) VerifyInternalEmail(c *gin.Context) {
	token := c.Query("token")
	if svcErr := h.authService.VerifyEmail(token, model.UserTypeInternal); svcErr != nil {
		dto.Error(c, svcErr.StatusCode, svcErr.Message, svcErr.Errors)
		return
	}

	dto.Success(c, http.StatusOK, "Email internal berhasil diverifikasi. Anda sekarang dapat login.", nil)
}

// RegisterExternal menangani POST /api/v1/external/register
func (h *UserAuthHandler) RegisterExternal(c *gin.Context) {
	var req dto.ExternalRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.Error(c, http.StatusBadRequest, "Data registrasi tidak lengkap atau tidak valid", err.Error())
		return
	}

	user, devVerifyURL, svcErr := h.authService.RegisterExternal(req)
	if svcErr != nil {
		dto.Error(c, svcErr.StatusCode, svcErr.Message, svcErr.Errors)
		return
	}

	respData := gin.H{"user": user}
	if devVerifyURL != "" {
		respData["dev_verify_url"] = devVerifyURL
	}
	dto.Success(c, http.StatusCreated, "Registrasi berhasil. Silakan cek email Anda untuk verifikasi.", respData)
}

// LoginExternal menangani POST /api/v1/external/login
func (h *UserAuthHandler) LoginExternal(c *gin.Context) {
	var req dto.ExternalLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.Error(c, http.StatusBadRequest, "Email dan password wajib diisi", err.Error())
		return
	}

	resp, svcErr := h.authService.LoginExternal(req)
	if svcErr != nil {
		dto.Error(c, svcErr.StatusCode, svcErr.Message, svcErr.Errors)
		return
	}

	dto.Success(c, http.StatusOK, "Login berhasil", resp)
}

// VerifyExternalEmail menangani GET /api/v1/external/verify-email?token=...
func (h *UserAuthHandler) VerifyExternalEmail(c *gin.Context) {
	token := c.Query("token")
	if svcErr := h.authService.VerifyEmail(token, model.UserTypeExternal); svcErr != nil {
		dto.Error(c, svcErr.StatusCode, svcErr.Message, svcErr.Errors)
		return
	}

	dto.Success(c, http.StatusOK, "Email berhasil diverifikasi. Anda sekarang dapat login.", nil)
}

// OAuthProvidersStatus menangani GET /api/v1/external/auth/providers
func (h *UserAuthHandler) OAuthProvidersStatus(c *gin.Context) {
	dto.Success(c, http.StatusOK, "Status konfigurasi OAuth", h.oauthService.GetProviderStatus())
}

// GoogleAuthInit menangani GET /api/v1/external/auth/google/init (untuk aplikasi Flutter Web/Desktop/Mobile)
func (h *UserAuthHandler) GoogleAuthInit(c *gin.Context) {
	authURL, pollToken, svcErr := h.oauthService.InitAuth(model.OAuthProviderGoogle)
	if svcErr != nil {
		dto.Error(c, svcErr.StatusCode, svcErr.Message, svcErr.Errors)
		return
	}
	dto.Success(c, http.StatusOK, "Sesi OAuth Google dibuat", gin.H{
		"auth_url":   authURL,
		"poll_token": pollToken,
	})
}

// OAuthPoll menangani GET /api/v1/external/auth/poll?token=...
func (h *UserAuthHandler) OAuthPoll(c *gin.Context) {
	token := c.Query("token")
	status, authResp, msg := h.oauthService.PollAuth(token)
	dto.Success(c, http.StatusOK, "Status sesi OAuth", gin.H{
		"status":  status,
		"message": msg,
		"auth":    authResp,
	})
}

// GoogleAuthRedirect menangani GET /api/v1/external/auth/google
func (h *UserAuthHandler) GoogleAuthRedirect(c *gin.Context) {
	h.oauthRedirect(c, model.OAuthProviderGoogle)
}

// GoogleAuthCallback menangani GET /api/v1/external/auth/google/callback
func (h *UserAuthHandler) GoogleAuthCallback(c *gin.Context) {
	h.oauthCallback(c, model.OAuthProviderGoogle)
}

// FacebookAuthRedirect menangani GET /api/v1/external/auth/facebook
func (h *UserAuthHandler) FacebookAuthRedirect(c *gin.Context) {
	h.oauthRedirect(c, model.OAuthProviderFacebook)
}

// FacebookAuthCallback menangani GET /api/v1/external/auth/facebook/callback
func (h *UserAuthHandler) FacebookAuthCallback(c *gin.Context) {
	h.oauthCallback(c, model.OAuthProviderFacebook)
}

func (h *UserAuthHandler) oauthRedirect(c *gin.Context, provider string) {
	url, svcErr := h.oauthService.GetAuthURL(provider)
	if svcErr != nil {
		dto.Error(c, svcErr.StatusCode, svcErr.Message, svcErr.Errors)
		return
	}
	c.Redirect(http.StatusTemporaryRedirect, url)
}

func (h *UserAuthHandler) oauthCallback(c *gin.Context, provider string) {
	if errParam := c.Query("error"); errParam != "" {
		dto.Error(c, http.StatusUnauthorized, "Otorisasi OAuth dibatalkan atau ditolak oleh pengguna", errParam)
		return
	}

	state := c.Query("state")
	code := c.Query("code")
	resp, hasPoll, svcErr := h.oauthService.HandleCallbackWithPoll(c.Request.Context(), provider, state, code)
	if svcErr != nil {
		if hasPoll {
			renderOAuthResultHTML(c, svcErr.StatusCode, false, "Login Google Gagal", svcErr.Message, "")
			return
		}
		dto.Error(c, svcErr.StatusCode, svcErr.Message, svcErr.Errors)
		return
	}

	if hasPoll {
		userLabel := ""
		if resp.User != nil {
			userLabel = fmt.Sprintf("%s (%s)", resp.User.Name, resp.User.Email)
		}
		renderOAuthResultHTML(c, http.StatusOK, true, "Login Google Berhasil!", "Akun Anda sudah masuk ke Portal LION. Tab ini dapat ditutup dan kembali ke aplikasi.", userLabel)
		return
	}

	dto.Success(c, http.StatusOK, "Login OAuth berhasil", resp)
}

func renderOAuthResultHTML(c *gin.Context, statusCode int, success bool, title, message, userInfo string) {
	accent := "#991B1B"
	icon := "&#10006;"
	bgBadge := "#FEE2E2"
	autoCloseScript := ""
	if success {
		accent = "#065F46"
		icon = "&#10004;"
		bgBadge = "#D1FAE5"
		autoCloseScript = `<script>setTimeout(function(){ window.close(); }, 1800);</script>`
	}

	userHTML := ""
	if userInfo != "" {
		userHTML = fmt.Sprintf(`<p style="margin:8px 0 0;font-size:14px;font-weight:600;color:#111827;">%s</p>`, html.EscapeString(userInfo))
	}

	page := fmt.Sprintf(`<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>%s - Portal LION BPK</title>
</head>
<body style="margin:0;min-height:100vh;display:flex;align-items:center;justify-content:center;background:#F9F6F0;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;">
  <div style="max-width:420px;width:90%%;background:#fff;border-radius:18px;padding:32px 28px;box-shadow:0 12px 30px rgba(0,0,0,0.08);text-align:center;">
    <div style="width:64px;height:64px;margin:0 auto 16px;border-radius:50%%;background:%s;color:%s;display:flex;align-items:center;justify-content:center;font-size:30px;font-weight:bold;">%s</div>
    <h1 style="margin:0 0 8px;font-size:20px;color:#111827;">%s</h1>
    %s
    <p style="margin:12px 0 0;font-size:14px;line-height:1.5;color:#4B5563;">%s</p>
    <button onclick="window.close()" style="margin-top:22px;padding:10px 22px;border:none;border-radius:10px;background:#7F1D1D;color:#fff;font-size:14px;font-weight:600;cursor:pointer;">Tutup Halaman</button>
  </div>
  %s
</body>
</html>`,
		html.EscapeString(title),
		bgBadge, accent, icon,
		html.EscapeString(title),
		userHTML,
		html.EscapeString(message),
		autoCloseScript,
	)
	c.Data(statusCode, "text/html; charset=utf-8", []byte(page))
}

// RefreshToken menangani POST /api/v1/auth/refresh
func (h *UserAuthHandler) RefreshToken(c *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.Error(c, http.StatusBadRequest, "Refresh token wajib diisi", err.Error())
		return
	}

	resp, svcErr := h.authService.RefreshAccessToken(req.RefreshToken)
	if svcErr != nil {
		dto.Error(c, svcErr.StatusCode, svcErr.Message, svcErr.Errors)
		return
	}

	dto.Success(c, http.StatusOK, "Token berhasil diperbarui", resp)
}

// Logout menangani POST /api/v1/auth/logout
func (h *UserAuthHandler) Logout(c *gin.Context) {
	var req dto.LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.Error(c, http.StatusBadRequest, "Refresh token wajib diisi untuk logout", err.Error())
		return
	}

	if svcErr := h.authService.Logout(req.RefreshToken); svcErr != nil {
		dto.Error(c, svcErr.StatusCode, svcErr.Message, svcErr.Errors)
		return
	}

	dto.Success(c, http.StatusOK, "Logout berhasil dan refresh token telah dicabut", nil)
}

// ForgotPassword menangani POST /api/v1/auth/forgot-password
func (h *UserAuthHandler) ForgotPassword(c *gin.Context) {
	var req dto.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.Error(c, http.StatusBadRequest, "Email wajib diisi", err.Error())
		return
	}

	if svcErr := h.authService.ForgotPassword(req.Email); svcErr != nil {
		dto.Error(c, svcErr.StatusCode, svcErr.Message, svcErr.Errors)
		return
	}

	dto.Success(c, http.StatusOK, "Jika email terdaftar, instruksi reset password telah dikirimkan.", nil)
}

// ResendVerification menangani POST /api/v1/auth/resend-verification
func (h *UserAuthHandler) ResendVerification(c *gin.Context) {
	var req dto.ResendVerificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.Error(c, http.StatusBadRequest, "Email wajib diisi", err.Error())
		return
	}

	devVerifyURL, svcErr := h.authService.ResendVerification(req)
	if svcErr != nil {
		dto.Error(c, svcErr.StatusCode, svcErr.Message, svcErr.Errors)
		return
	}

	var respData any
	if devVerifyURL != "" {
		respData = gin.H{"dev_verify_url": devVerifyURL}
	}
	dto.Success(c, http.StatusOK, "Tautan verifikasi baru telah dikirim. Silakan cek kotak masuk atau folder spam email Anda.", respData)
}

// ResetPassword menangani POST /api/v1/auth/reset-password
func (h *UserAuthHandler) ResetPassword(c *gin.Context) {
	var req dto.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.Error(c, http.StatusBadRequest, "Data reset password tidak lengkap", err.Error())
		return
	}

	if svcErr := h.authService.ResetPassword(req); svcErr != nil {
		dto.Error(c, svcErr.StatusCode, svcErr.Message, svcErr.Errors)
		return
	}

	dto.Success(c, http.StatusOK, "Kata sandi berhasil diatur ulang. Silakan login dengan kata sandi baru.", nil)
}

// Me menangani GET /api/v1/me (endpoint terproteksi untuk verifikasi access token)
func (h *UserAuthHandler) Me(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		dto.Error(c, http.StatusUnauthorized, "Sesi pengguna tidak ditemukan", nil)
		return
	}

	userID, ok := userIDVal.(uint)
	if !ok {
		dto.Error(c, http.StatusUnauthorized, "ID pengguna tidak valid", nil)
		return
	}

	user, svcErr := h.authService.GetProfile(userID)
	if svcErr != nil {
		dto.Error(c, svcErr.StatusCode, svcErr.Message, svcErr.Errors)
		return
	}

	dto.Success(c, http.StatusOK, "Profil pengguna aktif", gin.H{
		"user": user,
	})
}

