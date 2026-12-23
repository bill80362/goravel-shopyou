package services

import (
	"errors"
	"unicode/utf8"
)

var ErrInvalidAdminPassword = errors.New("密碼至少 8 碼且必須包含英文字母與數字")

func ValidateAdminPassword(password string) error {
	if utf8.RuneCountInString(password) < 8 {
		return ErrInvalidAdminPassword
	}

	hasLetter := false
	hasDigit := false
	for _, char := range password {
		switch {
		case char >= 'a' && char <= 'z':
			hasLetter = true
		case char >= 'A' && char <= 'Z':
			hasLetter = true
		case char >= '0' && char <= '9':
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return ErrInvalidAdminPassword
	}

	return nil
}
