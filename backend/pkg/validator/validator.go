package validator

import (
	"errors"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

var (
	phoneE164Regex = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
	validate       = validator.New()
)

var (
	ErrInvalidPhone = errors.New("nomor telepon harus berformat E.164 yang valid (contoh: +6281234567890)")
)

// NormalizePhone normalizes phone number to E.164 standard (+62...)
func NormalizePhone(phone string) (string, error) {
	clean := strings.TrimSpace(phone)
	clean = strings.ReplaceAll(clean, " ", "")
	clean = strings.ReplaceAll(clean, "-", "")

	if clean == "system" {
		return clean, nil
	}

	if strings.HasPrefix(clean, "08") {
		clean = "+62" + strings.TrimPrefix(clean, "0")
	} else if strings.HasPrefix(clean, "628") {
		clean = "+" + clean
	} else if strings.HasPrefix(clean, "8") {
		clean = "+62" + clean
	}

	if !phoneE164Regex.MatchString(clean) {
		return "", ErrInvalidPhone
	}

	return clean, nil
}

// ValidateStruct validates a struct using go-playground/validator
func ValidateStruct(s interface{}) error {
	return validate.Struct(s)
}

func GetValidator() *validator.Validate {
	return validate
}
