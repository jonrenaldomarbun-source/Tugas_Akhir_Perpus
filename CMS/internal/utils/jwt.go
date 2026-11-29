package utils

import (
	"errors"
	"time"

	"CMS/config"
	"CMS/internal/model"

	"github.com/golang-jwt/jwt/v5"
)

// AuthClaims adalah payload JWT untuk access token maupun refresh token
type AuthClaims struct {
	UserID    uint   `json:"user_id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	UserType  string `json:"user_type"`
	NipKtp    string `json:"nip_ktp,omitempty"`
	TokenType string `json:"token_type"` // "access" atau "refresh"
	jwt.RegisteredClaims
}

// GenerateAccessToken menerbitkan JWT access token berumur pendek
func GenerateAccessToken(user *model.User) (string, error) {
	now := time.Now()
	claims := AuthClaims{
		UserID:    user.ID,
		Email:     user.Email,
		Name:      user.Name,
		Role:      user.Role,
		UserType:  user.UserType,
		NipKtp:    user.NipKtp,
		TokenType: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(config.AppConfig.JWTAccessTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "LION-BPK-Lampung",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.AppConfig.JWTAccessSecret))
}

// GenerateRefreshToken menerbitkan JWT refresh token berumur panjang
func GenerateRefreshToken(user *model.User) (string, time.Time, error) {
	now := time.Now()
	expiresAt := now.Add(config.AppConfig.JWTRefreshTTL)
	claims := AuthClaims{
		UserID:    user.ID,
		Email:     user.Email,
		Name:      user.Name,
		Role:      user.Role,
		UserType:  user.UserType,
		TokenType: "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "LION-BPK-Lampung",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(config.AppConfig.JWTRefreshSecret))
	return signed, expiresAt, err
}

// ParseAccessToken memvalidasi access token menggunakan JWTAccessSecret
func ParseAccessToken(tokenString string) (*AuthClaims, error) {
	return parseTokenWithSecret(tokenString, config.AppConfig.JWTAccessSecret, "access")
}

// ParseRefreshToken memvalidasi refresh token menggunakan JWTRefreshSecret
func ParseRefreshToken(tokenString string) (*AuthClaims, error) {
	return parseTokenWithSecret(tokenString, config.AppConfig.JWTRefreshSecret, "refresh")
}

func parseTokenWithSecret(tokenString, secret, expectedType string) (*AuthClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &AuthClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("metode signing token tidak valid")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*AuthClaims)
	if !ok || !token.Valid {
		return nil, errors.New("token tidak valid atau telah kedaluwarsa")
	}
	if claims.TokenType != expectedType {
		return nil, errors.New("jenis token tidak sesuai")
	}
	return claims, nil
}

