package models

import "time"

type Category struct {
	ID         int        `json:"id"`
	Name       string     `json:"name" binding:"required"`
	CreatedAt  time.Time  `json:"created_at"`
	CreatedBy  *string    `json:"created_by,omitempty"`
	ModifiedAt *time.Time `json:"modified_at,omitempty"`
	ModifiedBy *string    `json:"modified_by,omitempty"`
}

type CategoryRequest struct {
	Name string `json:"name" binding:"required"`
}
