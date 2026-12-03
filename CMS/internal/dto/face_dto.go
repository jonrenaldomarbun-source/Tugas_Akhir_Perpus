package dto

import "time"

// FaceEnrollRequest adalah payload pendaftaran wajah oleh pengguna yang sudah login
type FaceEnrollRequest struct {
	Images          []string `json:"images" binding:"required,min=3,max=5"`
	ConsentAccepted bool     `json:"consent_accepted"`
	ConsentVersion  string   `json:"consent_version"`
}

// FaceLoginRequest adalah payload login menggunakan sampel wajah (1:1 jika email diisi, 1:N jika email kosong)
type FaceLoginRequest struct {
	Email          string   `json:"email"`
	Images         []string `json:"images" binding:"required,min=2,max=5"`
	ChallengeToken string   `json:"challenge_token"`
}

// FaceStatusResponse menampilkan status pendaftaran biometrik wajah pengguna
type FaceStatusResponse struct {
	Enrolled       bool       `json:"enrolled"`
	IsActive       bool       `json:"is_active"`
	SampleCount    int        `json:"sample_count,omitempty"`
	ConsentGivenAt *time.Time `json:"consent_given_at,omitempty"`
	ConsentVersion string     `json:"consent_version,omitempty"`
	LastVerifiedAt *time.Time `json:"last_verified_at,omitempty"`
	LockedUntil    *time.Time `json:"locked_until,omitempty"`
}

// FaceChallengeResponse berisi tantangan liveness acak berumur pendek
type FaceChallengeResponse struct {
	ChallengeToken string `json:"challenge_token"`
	Challenge      string `json:"challenge"`
	Instruction    string `json:"instruction"`
	ExpiresInSec   int    `json:"expires_in_sec"`
}

