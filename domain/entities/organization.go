package entities

import (
	"errors"
	"regexp"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Organization struct {
	gorm.Model
	ID        uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4()" json:"id"`
	Name      string    `gorm:"type:varchar(100)" json:"name"`
	Address   string    `gorm:"type:varchar(100)" json:"address"`
	CNPJ      string    `gorm:"type:varchar(18);unique" json:"cnpj"`
	EIN       string    `gorm:"type:varchar(10);unique" json:"ein"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func ValidateCNPJ(cnpj string) error {
	cnpjRegex := regexp.MustCompile(`^\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}$|^\d{14}$`)
	if !cnpjRegex.MatchString(cnpj) {
		return errors.New("invalid CNPJ format: must be XX.XXX.XXX/XXXX-XX or 14 numeric digits")
	}
	return nil
}
func ValidateEIN(ein string) error {
	einRegex := regexp.MustCompile(`^[0-9]{2}-?[0-9]{7}$`)
	if !einRegex.MatchString(ein) {
		return errors.New("invalid EIN format: must be XX-XXXXXXX or 9 numeric digits")
	}
	return nil
}
