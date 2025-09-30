package models

import (
	"time"

	"gorm.io/gorm"
)

// Post represents a blog post entity
// @Description Blog post information
type Post struct {
	ID        uint           `json:"id" gorm:"primarykey"`
	Title     string         `json:"title" gorm:"not null" validate:"required"`
	Content   string         `json:"content" gorm:"type:text;not null" validate:"required"`
	UserID    uint           `json:"user_id" gorm:"not null" validate:"required"`
	User      User           `json:"user,omitempty" gorm:"foreignKey:UserID"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

// PostCreateRequest represents the request body for creating a post
// @Description Post creation request
type PostCreateRequest struct {
	Title   string `json:"title" validate:"required" example:"My First Blog Post"`
	Content string `json:"content" validate:"required" example:"This is the content of my first blog post..."`
	UserID  uint   `json:"user_id" validate:"required" example:"1"`
}

// PostUpdateRequest represents the request body for updating a post
// @Description Post update request
type PostUpdateRequest struct {
	Title   string `json:"title,omitempty" example:"Updated Blog Post Title"`
	Content string `json:"content,omitempty" example:"Updated content..."`
	UserID  uint   `json:"user_id,omitempty" example:"1"`
}

// PostResponse represents the response body for post
// @Description Post response
type PostResponse struct {
	ID        uint         `json:"id" example:"1"`
	Title     string       `json:"title" example:"My First Blog Post"`
	Content   string       `json:"content" example:"This is the content..."`
	UserID    uint         `json:"user_id" example:"1"`
	User      UserResponse `json:"user,omitempty"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

// TableName returns the table name for Post model
func (Post) TableName() string {
	return "posts"
}
