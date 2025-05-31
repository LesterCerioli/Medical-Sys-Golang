package entities

import (
	"math/rand"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Subscription struct {
	gorm.Model
	ID                 uuid.UUID    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	SubscriptionNumber string       `json:"subscription_number" gorm:"type:varchar(28);unique;not null"`
	OrganizationID     uuid.UUID    `json:"organization_id" gorm:"type:uuid;not null"`
	Organization       Organization `json:"organization" gorm:"foreignKey:OrganizationID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Plan               string       `json:"plan" gorm:"not null"`
	StartDate          time.Time    `json:"start_date" gorm:"not null"`
	EndDate            *time.Time   `json:"end_date"`
	Status             string       `json:"status" gorm:"not null"`
	CreatedAt          time.Time    `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt          time.Time    `json:"updated_at" gorm:"autoUpdateTime"`
}

const (
	letterBytes = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	numberBytes = "0123456789"
)

// GenerateSubscriptionNumber gera um número de assinatura no formato AAAA123456789012345678901234
func GenerateSubscriptionNumber() string {
	rand.Seed(time.Now().UnixNano())

	// Gera 4 letras maiúsculas aleatórias
	letters := make([]byte, 4)
	for i := range letters {
		letters[i] = letterBytes[rand.Intn(len(letterBytes))]
	}

	// Gera 24 números aleatórios
	numbers := make([]byte, 24)
	for i := range numbers {
		numbers[i] = numberBytes[rand.Intn(len(numberBytes))]
	}

	return string(letters) + string(numbers)
}
func (s *Subscription) BeforeCreate(tx *gorm.DB) (err error) {
	s.SubscriptionNumber = GenerateSubscriptionNumber()
	return
}
