package entity

import (
    "database/sql"
)

// User represents a user in the system
type User struct {
	BaseEntity
	Username string         `json:"username" db:"username" validate:"required,min=3,max=50"`
	Email    string         `json:"email" db:"email" validate:"required,email"`
	Password string         `json:"-" db:"password"` // Don't serialize password
	FullName string         `json:"full_name" db:"full_name"`
	Picture  sql.NullString `json:"picture" db:"picture"`
	Phone    sql.NullString `json:"phone" db:"phone"`
	Status   int64          `json:"status" db:"status"`
	Role     string         `json:"role" db:"role"`
}

// UserStatus constants
const (
	UserStatusActive   = 1
	UserStatusInactive = 0
	UserStatusSuspended = -1
)

// UserRoles constants
const (
	UserRoleAdmin = "admin"
	UserRoleUser  = "user"
)

// IsActive checks if user is active
func (u *User) IsActive() bool {
	return u.Status == UserStatusActive
}

// HasRole checks if user has a specific role
func (u *User) HasRole(role string) bool {
	return u.Role == role
}

// IsAdmin checks if user is admin
func (u *User) IsAdmin() bool {
	return u.HasRole(UserRoleAdmin)
}
