package dto

import (
	"time"

	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
)

type UserResponse struct {
	ID        int32          `json:"id"`
	Username  string         `json:"username"`
	Name      string         `json:"name"`
	JK        string         `json:"jk"`
	Password  string         `json:"password"`
	Role      string         `json:"role"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `json:"deletedAt"`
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
