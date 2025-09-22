package api

// swagger:parameters create user
type CreateUserRequest struct {
	Username string `json:"username" validate:"required,min=3,max=50"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	FullName string `json:"full_name"`
	Phone    string `json:"phone"`
}

// swagger:parameters login user
type LoginUserRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

// swagger:parameters update user
type UpdateUserRequest struct {
	FullName string `json:"full_name"`
	Phone    string `json:"phone"`
}
