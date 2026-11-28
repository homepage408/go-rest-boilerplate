package request

type RegisterUser struct {
	Name     string `json:"name" validate:"required,min=3,max=100"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type RegisterUserResponse struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}
