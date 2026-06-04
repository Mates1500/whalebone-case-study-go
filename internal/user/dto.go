package user

import (
	"time"

	"github.com/google/uuid"
)

type SaveRequest struct {
	ExternalID  uuid.UUID  `json:"external_id"`
	Name        string     `json:"name" binding:"required"`
	Email       string     `json:"email" binding:"required,email"`
	DateOfBirth *time.Time `json:"date_of_birth" binding:"required"`
}

type Response struct {
	ExternalID  uuid.UUID `json:"external_id"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	DateOfBirth time.Time `json:"date_of_birth"`
}

func newResponse(u *User) Response {
	return Response{
		ExternalID:  u.ExternalID,
		Name:        u.Name,
		Email:       u.Email,
		DateOfBirth: u.DateOfBirth,
	}
}
