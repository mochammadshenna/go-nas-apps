package api

import (
	"time"
)

// swagger:response user detail response
type UserDetailResponse struct {
	ID        string     `json:"id"`
	Username  string     `json:"username"`
	Email     string     `json:"email"`
	FullName  string     `json:"full_name"`
	Picture   *string    `json:"picture,omitempty"`
	Phone     *string    `json:"phone,omitempty"`
	Status    int64      `json:"status"`
	Role      string     `json:"role"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// swagger:response login response
type LoginResponse struct {
	Token string            `json:"token"`
	User  UserDetailResponse `json:"user"`
}
