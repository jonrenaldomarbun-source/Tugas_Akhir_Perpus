package middleware

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"CMS/config"
	"CMS/internal/dto"
	"CMS/internal/model"
	"CMS/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type JWTClaims struct {
	UserID uint   `json:"user_id"`
	Email  string `json:"email"`
	Name   string `json:"name"`
	Role   string `json:"role"`
	NipKtp string `json:"nip_ktp"`
	jwt.RegisteredClaims
}

// GenerateToken menerbitkan token JWT dengan masa aktif 24 jam (untuk sesi Admin CMS)
func GenerateToken(user *model.User) (string, error) {
	claims := JWTClaims{
		UserID: user.ID,
		Email:  user.Email,
		Name:   user.Name,
		Role:   user.Role,
		NipKtp: user.NipKtp,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "LION-BPK-Lampung",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.AppConfig.JWTSecret))
}

// ValidateToken memvalidasi string token JWT sesi Admin CMS
func ValidateToken(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("metode signing token tidak valid")
		}
		return []byte(config.AppConfig.JWTSecret), nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok || !token.Valid {
		return nil, errors.New("token tidak valid atau telah kedaluwarsa")
	}

	return claims, nil
}

// JWTMiddleware memverifikasi token dari Authorization header atau Cookie 'lion_jwt' (untuk Admin CMS)
func JWTMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		var tokenString string

		authHeader := c.GetHeader("Authorization")
		if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
			tokenString = strings.TrimPrefix(authHeader, "Bearer ")
		} else {
			if cookie, err := c.Cookie("lion_jwt"); err == nil && cookie != "" {
				tokenString = cookie
			}
		}

		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"status":  "error",
				"message": "Akses ditolak: sesi login tidak ditemukan atau kedaluwarsa",
			})
			c.Abort()
			return
		}

		claims, err := ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"status":  "error",
				"message": "Token tidak valid: " + err.Error(),
			})
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Set("user_name", claims.Name)
		c.Set("user_role", claims.Role)
		c.Set("user_nip", claims.NipKtp)

		c.Next()
	}
}

// AdminOnlyMiddleware membatasi akses hanya untuk role 'admin' atau 'librarian'
func AdminOnlyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		roleVal, exists := c.Get("user_role")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{
				"status":  "error",
				"message": "Otorisasi peran pengguna tidak ditemukan",
			})
			c.Abort()
			return
		}

		role, ok := roleVal.(string)
		if !ok || (role != "admin" && role != "librarian") {
			c.JSON(http.StatusForbidden, gin.H{
				"status":  "error",
				"message": "Akses ditolak: Hanya Administrator / Pustakawan yang memiliki wewenang pada modul ini",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// UserAuthMiddleware memverifikasi JWT access token pengguna (internal maupun eksternal) dari Bearer header
func UserAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			dto.Error(c, http.StatusUnauthorized, "Token autentikasi tidak ditemukan", nil)
			c.Abort()
			return
		}

		tokenString := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		claims, err := utils.ParseAccessToken(tokenString)
		if err != nil {
			dto.Error(c, http.StatusUnauthorized, "Token tidak valid atau telah kedaluwarsa", nil)
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Set("user_name", claims.Name)
		c.Set("user_role", claims.Role)
		c.Set("user_type", claims.UserType)
		c.Set("user_nip", claims.NipKtp)

		c.Next()
	}
}

// RequireUserType membatasi endpoint berdasarkan tipe pengguna ('internal' atau 'external')
func RequireUserType(allowedTypes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		val, exists := c.Get("user_type")
		if !exists {
			dto.Error(c, http.StatusForbidden, "Tipe pengguna tidak ditemukan pada sesi", nil)
			c.Abort()
			return
		}

		userType, _ := val.(string)
		for _, allowed := range allowedTypes {
			if userType == allowed {
				c.Next()
				return
			}
		}

		dto.Error(c, http.StatusForbidden, "Akses ditolak: tipe akun Anda tidak memiliki izin untuk endpoint ini", nil)
		c.Abort()
	}
}
