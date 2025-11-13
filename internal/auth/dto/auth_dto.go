package dto

type LoginRequest struct {
	Username string `form:"username" json:"username" validate:"required,min=3,max=30"`
	Password string `form:"password" json:"password" validate:"required,min=5,max=30"`
}

type LogoutRequest struct {
	Username string `form:"username" json:"username" validate:"required,min=3,max=30"`
}
