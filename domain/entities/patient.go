package entities

import (
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Patient struct {
	gorm.Model
	ID             uuid.UUID    `json:"id" gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	OrganizationID uuid.UUID    `json:"organization_id" gorm:"type:uuid;not null;index"`
	Organization   Organization `json:"organization" gorm:"foreignKey:OrganizationID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	CPF            string       `json:"cpf" gorm:"unique"`
	SSN            string       `json:"ssn" gorm:"unique"`
	Name           string       `json:"name"`
	DOB            time.Time    `json:"dob"`
	Gender         string       `json:"gender"`
	Address        string       `json:"address"`
	Contact        string       `json:"contact"`
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func ValidaCPF(cpf string) error {
	cpf = strings.ReplaceAll(cpf, ".", "")
	cpf = strings.ReplaceAll(cpf, "-", "")

	if len(cpf) != 11 {
		return errors.New("CPF deve ter 11 dígitos")
	}

	invalidCPFs := map[string]bool{
		"00000000000": true,
		"11111111111": true,
		"22222222222": true,
		"33333333333": true,
		"44444444444": true,
		"55555555555": true,
		"66666666666": true,
		"77777777777": true,
		"88888888888": true,
		"99999999999": true,
	}

	if invalidCPFs[cpf] {
		return errors.New("CPF inválido")
	}

	var soma1 int
	for i := 0; i < 9; i++ {
		n := int(cpf[i] - '0')
		soma1 += n * (10 - i)
	}
	digito1 := (soma1 * 10) % 11
	if digito1 == 10 || digito1 == 11 {
		digito1 = 0
	}
	if int(cpf[9]-'0') != digito1 {
		return errors.New("CPF inválido")
	}

	var soma2 int
	for i := 0; i < 10; i++ {
		n := int(cpf[i] - '0')
		soma2 += n * (11 - i)
	}
	digito2 := (soma2 * 10) % 11
	if digito2 == 10 || digito2 == 11 {
		digito2 = 0
	}
	if int(cpf[10]-'0') != digito2 {
		return errors.New("CPF inválido")
	}

	return nil
}
func ValidateSSN(ssn string) error {
	cleanedSSN := strings.ReplaceAll(ssn, "-", "") // Fixed: changed string.ReplaceAll to strings.ReplaceAll
	cleanedSSN = strings.ReplaceAll(cleanedSSN, " ", "")

	if len(cleanedSSN) != 9 {
		return errors.New("SSN must be 9 digits")
	}
	pattern := `^(?!000|666|9\d{2})([0-8]\d{2})(?!00)(\d{2})(?!0000)(\d{4})$`
	matched, err := regexp.MatchString(pattern, cleanedSSN)
	if err != nil {
		return err
	}
	if !matched {
		return errors.New("invalid SSN format")
	}
	invalidSSNs := []string{
		"123456789",
		"111111111",
		"222222222",
	}
	for _, invalid := range invalidSSNs {
		if cleanedSSN == invalid {
			return errors.New("invalid SSN number")
		}
	}

	return nil
}

func (p *Patient) ValidaPaciente() error {

	if err := ValidaCPF(p.CPF); err != nil {
		return err
	}
	if p.SSN != "" {
		if err := ValidateSSN(p.SSN); err != nil {
			return err
		}
	}
	return nil
}
