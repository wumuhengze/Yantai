// Package validate wraps github.com/go-playground/validator/v10 with custom
// validation rules for Chinese business scenarios (mobile phone, ID card, etc.).
//
// It is a Tier 0 foundation package — it MUST NOT import any other Yantai
// framework package.
package validate

import (
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

// mobileRE is the compiled regex for Chinese mobile phone numbers.
var mobileRE = regexp.MustCompile(`^1[3-9]\d{9}$`)

// idcardWeights holds the weighting factors for the 17 leading digits of a
// Chinese 18-digit ID card number.
var idcardWeights = [17]int{7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2}

// idcardCheckCodes maps the checksum remainder (sum mod 11) to the expected
// 18th character according to GB 11643-1999.
const idcardCheckCodes = "10X98765432"

// Validator wraps *validator.Validate and adds custom validation rules.
type Validator struct {
	v *validator.Validate
}

// New creates a Validator with default custom rules registered.
//
// Registered tags:
//   - "mobile" — Chinese mobile phone number (11 digits starting with 1[3-9])
//   - "idcard" — Chinese 18-digit ID card number with checksum verification
func New() *Validator {
	v := validator.New()
	vw := &Validator{v: v}

	_ = vw.RegisterValidation("mobile", validateMobile)
	_ = vw.RegisterValidation("idcard", validateIDCard)

	return vw
}

// Struct validates a struct and returns field-level errors.
//
// Returns nil if valid, otherwise returns validator.ValidationErrors which
// implement the error interface and can be iterated for per-field details.
func (v *Validator) Struct(s any) error {
	return v.v.Struct(s)
}

// RegisterValidation registers a custom validation function identified by tag.
//
// tag is the name used in struct field tags (e.g., `validate:"mobile"`).
func (v *Validator) RegisterValidation(tag string, fn validator.Func) error {
	return v.v.RegisterValidation(tag, fn)
}

// Default is a pre-configured global Validator instance for convenience.
var Default = New()

// Struct validates a struct using the Default instance.
func Struct(s any) error {
	return Default.Struct(s)
}

// validateMobile validates that a field is a Chinese mobile phone number.
func validateMobile(fl validator.FieldLevel) bool {
	return mobileRE.MatchString(fl.Field().String())
}

// validateIDCard validates that a field is a valid Chinese 18-digit ID card
// number, including checksum verification per GB 11643-1999.
func validateIDCard(fl validator.FieldLevel) bool {
	s := fl.Field().String()
	if len(s) != 18 {
		return false
	}

	// First 17 characters must be digits.
	for i := 0; i < 17; i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}

	// Last character must be a digit or X/x.
	last := s[17]
	if !((last >= '0' && last <= '9') || last == 'X' || last == 'x') {
		return false
	}

	// Weighted sum checksum.
	sum := 0
	for i := 0; i < 17; i++ {
		sum += int(s[i]-'0') * idcardWeights[i]
	}

	expected := idcardCheckCodes[sum%11]
	return byte(strings.ToUpper(string(last))[0]) == expected
}
