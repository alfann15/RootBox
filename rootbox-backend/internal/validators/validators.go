package validators

import (
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/go-playground/validator/v10"
)

var (
	once     sync.Once
	instance *validator.Validate

	usernameRegex = regexp.MustCompile(`^[a-z0-9_.]{3,30}$`)
)

// Validator return singleton validator instance dengan custom rules.
func Validator() *validator.Validate {
	once.Do(func() {
		v := validator.New(validator.WithRequiredStructEnabled())

		// Custom: username (lowercase alphanumeric + dot + underscore, 3-30 chars)
		_ = v.RegisterValidation("username", func(fl validator.FieldLevel) bool {
			return usernameRegex.MatchString(fl.Field().String())
		})

		// Custom: password strength (min 8, ada huruf & angka)
		_ = v.RegisterValidation("password", func(fl validator.FieldLevel) bool {
			s := fl.Field().String()
			if len(s) < 8 || len(s) > 72 {
				return false
			}
			hasLetter, hasDigit := false, false
			for _, r := range s {
				switch {
				case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'):
					hasLetter = true
				case r >= '0' && r <= '9':
					hasDigit = true
				}
			}
			return hasLetter && hasDigit
		})

		instance = v
	})
	return instance
}

// FormatErrors memformat validation errors menjadi map field -> message
// yang user-friendly.
func FormatErrors(err error) map[string]string {
	out := map[string]string{}
	verrs, ok := err.(validator.ValidationErrors)
	if !ok {
		out["_"] = err.Error()
		return out
	}

	for _, fe := range verrs {
		field := strings.ToLower(fe.Field())
		out[field] = humanMessage(fe)
	}
	return out
}

func humanMessage(fe validator.FieldError) string {
	field := strings.ToLower(fe.Field())
	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "email":
		return fmt.Sprintf("%s must be a valid email address", field)
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", field, fe.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s characters", field, fe.Param())
	case "username":
		return "username must be 3-30 lowercase characters (a-z, 0-9, dot, underscore)"
	case "password":
		return "password must be at least 8 characters with letters and numbers"
	default:
		return fmt.Sprintf("%s is invalid (%s)", field, fe.Tag())
	}
}
