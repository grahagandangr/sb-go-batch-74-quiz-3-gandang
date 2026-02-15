package models

import "time"

type Book struct {
	ID          int        `json:"id"`
	Title       string     `json:"title" binding:"required"`
	Description *string    `json:"description,omitempty"`
	ImageURL    *string    `json:"image_url,omitempty"`
	ReleaseYear int        `json:"release_year" binding:"required,min=1980,max=2024"`
	Price       *int       `json:"price,omitempty"`
	TotalPage   int        `json:"total_page" binding:"required"`
	Thickness   string     `json:"thickness"`
	CategoryID  int        `json:"category_id" binding:"required"`
	CreatedAt   time.Time  `json:"created_at"`
	CreatedBy   *string    `json:"created_by,omitempty"`
	ModifiedAt  *time.Time `json:"modified_at,omitempty"`
	ModifiedBy  *string    `json:"modified_by,omitempty"`
}

type BookRequest struct {
	Title       string  `json:"title" binding:"required"`
	Description *string `json:"description,omitempty"`
	ImageURL    *string `json:"image_url,omitempty"`
	ReleaseYear int     `json:"release_year" binding:"required,min=1980,max=2024"`
	Price       *int    `json:"price,omitempty"`
	TotalPage   int     `json:"total_page" binding:"required"`
	CategoryID  int     `json:"category_id" binding:"required"`
}
