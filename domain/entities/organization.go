package entities

import (
    "time"
    "github.com/google/uuid"
)

type Organization struct {
    ID        uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4()"`
    Name      string    `gorm:"type:varchar(100)"`
    Address   string    `gorm:"type:varchar(100)"`
    CreatedAt time.Time
    UpdatedAt time.Time
}
