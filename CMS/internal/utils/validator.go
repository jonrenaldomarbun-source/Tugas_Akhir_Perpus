package utils

import (
	"net/mail"
	"strings"
	"unicode"
)

// ValidateEmailFormat memeriksa apakah format email valid sesuai RFC 5322
func ValidateEmailFormat(email string) bool {
	trimmed := strings.TrimSpace(email)
	if trimmed == "" || strings.ContainsAny(trimmed, " \t\n\r") {
		return false
	}
	addr, err := mail.ParseAddress(trimmed)
	if err != nil || addr.Address != trimmed {
		return false
	}
	parts := strings.Split(trimmed, "@")
	return len(parts) == 2 && strings.Contains(parts[1], ".")
}

// IsInternalEmail memeriksa apakah email menggunakan domain khusus internal (contoh: @bpk.go.id)
func IsInternalEmail(email, allowedDomain string) bool {
	normEmail := strings.ToLower(strings.TrimSpace(email))
	normDomain := strings.ToLower(strings.TrimSpace(allowedDomain))
	if normDomain == "" {
		return false
	}
	if !strings.HasPrefix(normDomain, "@") {
		normDomain = "@" + normDomain
	}
	return ValidateEmailFormat(normEmail) && strings.HasSuffix(normEmail, normDomain)
}

// ValidatePasswordStrength memastikan password minimal 8 karakter dan mengandung huruf besar, huruf kecil, serta angka
func ValidatePasswordStrength(password string) []string {
	var errs []string
	if len(password) < 8 {
		errs = append(errs, "Password minimal harus 8 karakter")
	}

	var hasUpper, hasLower, hasDigit bool
	for _, r := range password {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsDigit(r):
			hasDigit = true
		}
	}

	if !hasUpper {
		errs = append(errs, "Password harus mengandung minimal 1 huruf besar")
	}
	if !hasLower {
		errs = append(errs, "Password harus mengandung minimal 1 huruf kecil")
	}
	if !hasDigit {
		errs = append(errs, "Password harus mengandung minimal 1 angka")
	}

	return errs
}

