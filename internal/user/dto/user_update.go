package dto

type UpdateUserRequest struct {
	Username string `json:"username" validate:"required,min=3,max=30"`
	Name     string `json:"name" validate:"required"`
	JK       string `json:"jk" validate:"required"`
	Password string `json:"password" validate:"required,min=5,max=30"`
	Role     string `json:"role" validate:"required"`
}
