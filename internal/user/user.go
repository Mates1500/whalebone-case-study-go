package user

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ExternalID  uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name        string    `gorm:"not null"`
	Email       string    `gorm:"not null"`
	DateOfBirth time.Time `gorm:"not null"`
}
