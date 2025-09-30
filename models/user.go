package models

import (
	"time"

	"gorm.io/gorm"
)

// User represents a user entity in the system
// @Description User account information
type User struct {
	ID        uint           `json:"id" gorm:"primarykey"`
	Name      string         `json:"name" gorm:"not null" validate:"required"`
	Email     string         `json:"email" gorm:"uniqueIndex;not null" validate:"required,email"`
	Password  string         `json:"password,omitempty" gorm:"not null" validate:"required,min=6"`
	Posts     []Post         `json:"posts,omitempty" gorm:"foreignKey:UserID"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

// UserCreateRequest represents the request body for creating a user
// @Description User creation request
type UserCreateRequest struct {
	Name     string `json:"name" validate:"required" example:"John Doe"`
	Email    string `json:"email" validate:"required,email" example:"john@example.com"`
	Password string `json:"password" validate:"required,min=6" example:"password123"`
}

// UserUpdateRequest represents the request body for updating a user
// @Description User update request
type UserUpdateRequest struct {
	Name     string `json:"name,omitempty" example:"John Doe Updated"`
	Email    string `json:"email,omitempty" example:"john.updated@example.com"`
	Password string `json:"password,omitempty" example:"newpassword123"`
}

// UserResponse represents the response body for user (without password)
// @Description User response
type UserResponse struct {
	ID        uint      `json:"id" example:"1"`
	Name      string    `json:"name" example:"John Doe"`
	Email     string    `json:"email" example:"john@example.com"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name for User model
func (User) TableName() string {
	return "users"
}
