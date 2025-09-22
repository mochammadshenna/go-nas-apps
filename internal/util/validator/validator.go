package validator

import (
    "net/mail"
    "regexp"
    "strings"

    "github.com/go-playground/validator/v10"
)

// Validate holds the validator instance
type Validate struct {
	*validator.Validate
}

// New creates a new validator with custom rules
func New() *Validate {
	v := validator.New()

	// Register custom validation rules
	v.RegisterValidation("datetime", validateDatetimeRFC3339)
	v.RegisterValidation("custom_email", validateCustomEmail)
	v.RegisterValidation("no_spaces", validateNoSpaces)

	return &Validate{Validate: v}
}

// ValidateStruct validates a struct
func (v *Validate) ValidateStruct(s interface{}) error {
	return v.Validate.Struct(s)
}

// ValidateVar validates a single variable
func (v *Validate) ValidateVar(field interface{}, tag string) error {
	return v.Validate.Var(field, tag)
}

// Custom validation functions

// validateDatetimeRFC3339 validates datetime in RFC3339 format
func validateDatetimeRFC3339(fl validator.FieldLevel) bool {
	dateStr := fl.Field().String()
	if dateStr == "" {
		return true // Let required validation handle empty values
	}

	// Simple RFC3339 check
	pattern := `^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$`
	matched, _ := regexp.MatchString(pattern, dateStr)
	return matched
}

// validateCustomEmail validates email format
func validateCustomEmail(fl validator.FieldLevel) bool {
	email := fl.Field().String()
	if email == "" {
		return true
	}

	_, err := mail.ParseAddress(email)
	return err == nil
}

// validateNoSpaces validates that string has no spaces
func validateNoSpaces(fl validator.FieldLevel) bool {
	str := fl.Field().String()
	return !strings.Contains(str, " ")
}

// ValidatePassword validates password strength
func ValidatePassword(password string) []string {
	var errors []string

	if len(password) < 8 {
		errors = append(errors, "password must be at least 8 characters")
	}

	if !regexp.MustCompile(`[a-z]`).MatchString(password) {
		errors = append(errors, "password must contain at least one lowercase letter")
	}

	if !regexp.MustCompile(`[A-Z]`).MatchString(password) {
		errors = append(errors, "password must contain at least one uppercase letter")
	}

	if !regexp.MustCompile(`\d`).MatchString(password) {
		errors = append(errors, "password must contain at least one number")
	}

	if !regexp.MustCompile(`[!@#$%^&*(),.?":{}|<>]`).MatchString(password) {
		errors = append(errors, "password must contain at least one special character")
	}

	return errors
}
