package dto

import (
	"time"

	"github.com/go-playground/validator/v10"
)

type CategoryResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
}

type CakeResponse struct {
	ID         int32     `json:"id"`
	CategoryID int32     `json:"categoryId"`
	Name       string    `json:"name"`
	Price      int       `json:"price"`
	Stock      int       `json:"stock"`
	Image      string    `json:"image"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
	// DeletedAt  gorm.DeletedAt `json:"deletedAt"`
	Category CategoryResponse
}

type ValidationErrorResponse struct {
	Field string `json:"field"`
	Error string `json:"error"`
}

func ParseValidationErrors(err error) []ValidationErrorResponse {
	var out []ValidationErrorResponse
	if ve, ok := err.(validator.ValidationErrors); ok {
		for _, fe := range ve {
			out = append(out, ValidationErrorResponse{
				Field: fe.Field(),
				Error: fe.Tag(),
			})
		}
	}
	return out
}
