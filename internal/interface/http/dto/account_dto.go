package dto

import (
	"time"
)

type CreateAccountRequest struct {
	Name     string `json:"name" binding:"required" example:"João Silva"`
	Document string `json:"document" binding:"required" example:"123.456.789-00"`
}

type UpdateAccountRequest struct {
	Name     string `json:"name" binding:"required" example:"João Silva"`
	Document string `json:"document" binding:"required" example:"123.456.789-00"`
}

type AccountResponse struct {
	ID        string    `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Name      string    `json:"name" example:"João Silva"`
	Document  string    `json:"document" example:"123.456.789-00"`
	Balance   float64   `json:"balance" example:"1000.50"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
