package request

import (
	"time"
)

type RegisterUser struct {
	Name     string `json:"name" validate:"required,min=3,max=100"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}
type RegisterUserRow struct {
	FullName  string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

type RegisterUserResponse struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}
