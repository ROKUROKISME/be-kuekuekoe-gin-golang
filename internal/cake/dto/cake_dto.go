package dto

// dto json berarti data yang diterima dari json, kalau pake form, harus ubah jadi form
// tapi bisa juga Name       string `json:"name" form:"name" validate:"required"`
type CreateCakeRequest struct {
	CategoryID int32  `form:"categoryId" json:"categoryId" validate:"required,min=1,max=9999"`
	Name       string `form:"name" json:"name"  validate:"required"`
	Price      int    `form:"price" json:"price" validate:"required,min=0,max=99999999"`
	Stock      int    `form:"stock" json:"stock" validate:"required,min=1,max=9999"`
	Image      string `form:"image" json:"image" validate:"required,min=1,max=100"`
}

type UpdateCakeRequest struct {
	CategoryID int32   `form:"categoryId" json:"categoryId" validate:"required,min=1,max=9999"`
	Name       string  `form:"name" json:"name" validate:"required"`
	Price      int     `form:"price" json:"price" validate:"required,min=0,max=99999999"`
	Stock      int     `form:"stock" json:"stock" validate:"required,min=1,max=9999"`
	Image      *string `form:"image" json:"image"`
}
