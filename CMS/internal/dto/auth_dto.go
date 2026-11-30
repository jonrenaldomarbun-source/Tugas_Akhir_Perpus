package dto

import "CMS/internal/model"

// InternalRegisterRequest adalah payload registrasi khusus pegawai internal BPK
type InternalRegisterRequest struct {
	FullName        string `json:"full_name" binding:"required"`
	Email           string `json:"email" binding:"required"`
	NIP             string `json:"nip" binding:"required"`
	UnitKerja       string `json:"unit_kerja" binding:"required"`
	Password        string `json:"password" binding:"required"`
	ConfirmPassword string `json:"confirm_password" binding:"required"`
}

// InternalLoginRequest adalah payload login khusus pegawai internal BPK
type InternalLoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// ExternalRegisterRequest adalah payload registrasi pengguna eksternal (publik) via email
type ExternalRegisterRequest struct {
	FullName        string `json:"full_name" binding:"required"`
	Email           string `json:"email" binding:"required"`
	Phone           string `json:"phone"` // Opsional
	Password        string `json:"password" binding:"required"`
	ConfirmPassword string `json:"confirm_password" binding:"required"`
}

// ExternalLoginRequest adalah payload login pengguna eksternal (publik) via email
type ExternalLoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// RefreshTokenRequest adalah payload untuk memperbarui access token
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// LogoutRequest adalah payload untuk mencabut (revoke) refresh token
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// ForgotPasswordRequest adalah payload permintaan reset password
type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required"`
}

// ResendVerificationRequest adalah payload permintaan kirim ulang email verifikasi
type ResendVerificationRequest struct {
	Email    string `json:"email" binding:"required"`
	UserType string `json:"user_type"` // Opsional: "internal" atau "external"
}

// ResetPasswordRequest adalah payload untuk mengatur ulang password dengan token
type ResetPasswordRequest struct {
	Token           string `json:"token" binding:"required"`
	Password        string `json:"password" binding:"required"`
	ConfirmPassword string `json:"confirm_password" binding:"required"`
}

// AuthTokenResponse adalah payload respons saat login atau refresh berhasil
type AuthTokenResponse struct {
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	TokenType    string      `json:"token_type"`
	ExpiresIn    int64       `json:"expires_in"`
	User         *model.User `json:"user"`
}

