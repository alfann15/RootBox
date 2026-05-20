package utils

import (
	"errors"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 12

// HashPassword menghash password menggunakan bcrypt dengan cost 12.
func HashPassword(password string) (string, error) {
	if len(password) > 72 {
		// bcrypt limit; cegah panic
		return "", errors.New("password too long (max 72 bytes)")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// VerifyPassword membandingkan plain password dengan hash.
// Mengembalikan true jika cocok.
func VerifyPassword(hash, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// PasswordStrengthError memberikan informasi kekurangan password.
type PasswordStrengthError struct {
	Reason string
}

func (e *PasswordStrengthError) Error() string {
	return e.Reason
}

// ValidatePasswordStrength cek password memenuhi syarat:
// - Min 8 karakter
// - Mengandung huruf
// - Mengandung angka
func ValidatePasswordStrength(password string) error {
	if len(password) < 8 {
		return &PasswordStrengthError{Reason: "Password must be at least 8 characters"}
	}
	if len(password) > 72 {
		return &PasswordStrengthError{Reason: "Password must be at most 72 characters"}
	}

	var hasLetter, hasDigit bool
	for _, ch := range password {
		switch {
		case unicode.IsLetter(ch):
			hasLetter = true
		case unicode.IsDigit(ch):
			hasDigit = true
		}
	}

	if !hasLetter {
		return &PasswordStrengthError{Reason: "Password must contain at least one letter"}
	}
	if !hasDigit {
		return &PasswordStrengthError{Reason: "Password must contain at least one number"}
	}
	return nil
}
