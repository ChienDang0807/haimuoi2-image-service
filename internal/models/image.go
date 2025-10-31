package models

import (
	"time"

	"github.com/google/uuid"
)

type Image struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Filename    string    `json:"filename" db:"filename"`
	OriginalName string    `json:"original_name" db:"original_name"`
	ContentType string    `json:"content_type" db:"content_type"`
	Size        int64     `json:"size" db:"size"`
	Width       int       `json:"width" db:"width"`
	Height      int       `json:"height" db:"height"`
	Bucket      string    `json:"bucket" db:"bucket"`
	ObjectKey   string    `json:"object_key" db:"object_key"`
	URL         string    `json:"url" db:"url"`
	UserID      *uuid.UUID `json:"user_id,omitempty" db:"user_id"`
	Category    string    `json:"category" db:"category"`
	Tags        []string  `json:"tags" db:"tags"`
	Metadata    map[string]interface{} `json:"metadata" db:"metadata"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type ImageUploadRequest struct {
	Category string   `json:"category" binding:"required"`
	Tags     []string `json:"tags"`
	Metadata map[string]interface{} `json:"metadata"`
}

type ImageResizeRequest struct {
	Width  int    `json:"width" binding:"required,min=1,max=4096"`
	Height int    `json:"height" binding:"required,min=1,max=4096"`
	Format string `json:"format" binding:"omitempty,oneof=jpg jpeg png webp"`
}

type ImageListResponse struct {
	Images []Image `json:"images"`
	Total  int     `json:"total"`
	Page   int     `json:"page"`
	Limit  int     `json:"limit"`
}

type ImageStats struct {
	TotalImages   int64 `json:"total_images"`
	TotalSize     int64 `json:"total_size"`
	ImagesByType  map[string]int64 `json:"images_by_type"`
	ImagesByMonth map[string]int64 `json:"images_by_month"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}
