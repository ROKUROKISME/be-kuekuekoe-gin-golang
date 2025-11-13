package mapper

import (
	"be-kuekuekoe/internal/cake/dto"
	"be-kuekuekoe/internal/cake/entity"
)

func ToCakeResponse(c entity.Cake) dto.CakeResponse {
	return dto.CakeResponse{
		ID:         c.ID,
		CategoryID: c.CategoryID,
		Name:       c.Name,
		Price:      int(c.Price),
		Stock:      int(c.Stock),
		Image:      c.Image,
		CreatedAt:  c.CreatedAt,
		UpdatedAt:  c.UpdatedAt,
		Category: dto.CategoryResponse{
			ID:   c.Category.ID,
			Name: c.Category.Name,
		},
	}
}

func ToCakesResponses(cakes []entity.Cake) []dto.CakeResponse {

	res := make([]dto.CakeResponse, len(cakes))
	for i, c := range cakes {
		res[i] = ToCakeResponse(c)

	}
	return res
}
func ToCakeResponses(cake *entity.Cake) *dto.CakeResponse {

	if cake == nil {
		return nil
	}
	res := ToCakeResponse(*cake)
	return &res
}
