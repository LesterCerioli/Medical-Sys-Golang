package initializers

import (
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/validator"
)

func RegisterCustomValidations(v *validator.Validate) {
	v.RegisterValidation("npi", validateNPI)
	v.RegisterValidation("dea", validateDEA)
	v.RegisterValidation("ssn", validateSSN)
	v.RegisterValidation("ein", validateEIN)
	v.RegisterValidation("deacdates", validateDEADates)
}

// NPI Validation (National Provider Identifier)
func validateNPI(fl validator.FieldLevel) bool {
	npi := fl.Field().String()

	// Check out basic format
	if len(npi) != 10 {
		return false
	}

	sum := 24 // Fixxed initial value for NPI
	for i, c := range npi[:9] {
		digit := int(c - '0')
		if i%2 == 0 {
			digit *= 2
			if digit > 9 {
				digit = (digit / 10) + (digit % 10)
			}
		}
		sum += digit
	}

	checkDigit := int(npi[9] - '0')
	return (sum+checkDigit)%10 == 0
}

// DEA Number validation
func validateDEA(fl validator.FieldLevel) bool {
	dea := strings.ToUpper(fl.Field().String())

	// Formato: 2 letras + 7 dígitos
	if !regexp.MustCompile(`^[A-Z]{2}\d{7}$`).MatchString(dea) {
		return false
	}

	// First letter must be A, B, F, or M
	validFirstChar := map[byte]bool{'A': true, 'B': true, 'F': true, 'M': true}
	if !validFirstChar[dea[0]] {
		return false
	}

	// Check digit
	weights := []int{1, 2, 1, 2, 1, 2, 1}
	sum := 0
	for i := 2; i < 8; i++ {
		digit := int(dea[i] - '0')
		sum += digit * weights[i-2]
	}

	checkDigit := int(dea[8] - '0')
	return sum%10 == checkDigit
}

// SSN Validation
func validateSSN(fl validator.FieldLevel) bool {
	ssn := fl.Field().String()

	// Basic format
	if !regexp.MustCompile(`^\d{3}-\d{2}-\d{4}$`).MatchString(ssn) {
		return false
	}

	parts := strings.Split(ssn, "-")

	// Specific rule
	if parts[0] == "000" || parts[0] == "666" || (parts[0] >= "900" && parts[0] <= "999") {
		return false
	}
	if parts[1] == "00" {
		return false
	}
	if parts[2] == "0000" {
		return false
	}

	return true
}

// EIN Validation
func validateEIN(fl validator.FieldLevel) bool {
	ein := fl.Field().String()

	// Basic format
	if !regexp.MustCompile(`^\d{2}-\d{7}$`).MatchString(ein) {
		return false
	}

	// Valid prefixes
	validPrefixes := []string{"01", "02", "03", "04", "05", "06", "10", "12", "20", "21"}
	prefix := ein[:2]
	for _, p := range validPrefixes {
		if p == prefix {
			return true
		}
	}

	return false
}

// DEA dates validation
func validateDEADates(fl validator.FieldLevel) bool {
	parent := fl.Parent()
	if parent.Kind() != reflect.Struct {
		return false
	}

	issueDateField := parent.FieldByName("DEAIssueDate")
	expDateField := parent.FieldByName("DEAExpirationDate")

	if !issueDateField.IsValid() || !expDateField.IsValid() {
		return false
	}

	issueDate, ok1 := issueDateField.Interface().(time.Time)
	expDate, ok2 := expDateField.Interface().(time.Time)

	if !ok1 || !ok2 {
		return false
	}

	return expDate.After(issueDate)
}
func validateCPF(fl validator.FieldLevel) bool {
	cpf := regexp.MustCompile(`\D`).ReplaceAllString(fl.Field().String(), "")

	if len(cpf) != 11 {
		return false
	}

	if allEqual(cpf) {
		return false
	}

	sum := 0
	for i := 0; i < 9; i++ {
		num, _ := strconv.Atoi(string(cpf[i]))
		sum += num * (10 - i)
	}
	rest := sum % 11
	digit1 := 0
	if rest >= 2 {
		digit1 = 11 - rest
	}

	sum = 0
	for i := 0; i < 10; i++ {
		num, _ := strconv.Atoi(string(cpf[i]))
		sum += num * (11 - i)
	}
	rest = sum % 11
	digit2 := 0
	if rest >= 2 {
		digit2 = 11 - rest
	}

	return cpf[9] == strconv.Itoa(digit1)[0] && cpf[10] == strconv.Itoa(digit2)[0]
}
func validateCNPJ(fl validator.FieldLevel) bool {
	cnpj := regexp.MustCompile(`\D`).ReplaceAllString(fl.Field().String(), "")

	if len(cnpj) != 14 {
		return false
	}

	if allEqual(cnpj) {
		return false
	}

	weights := []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	sum := 0
	for i := 0; i < 12; i++ {
		num, _ := strconv.Atoi(string(cnpj[i]))
		sum += num * weights[i]
	}
	rest := sum % 11
	digit1 := 0
	if rest >= 2 {
		digit1 = 11 - rest
	}

	weights = []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	sum = 0
	for i := 0; i < 13; i++ {
		num, _ := strconv.Atoi(string(cnpj[i]))
		sum += num * weights[i]
	}
	rest = sum % 11
	digit2 := 0
	if rest >= 2 {
		digit2 = 11 - rest
	}

	return cnpj[12] == strconv.Itoa(digit1)[0] && cnpj[13] == strconv.Itoa(digit2)[0]
}
func allEqual(s string) bool {
	if len(s) < 1 {
		return false
	}

	first := s[0]
	for _, c := range s[1:] {
		if byte(c) != first {
			return false
		}
	}
	return true
}
