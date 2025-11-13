package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"be-kuekuekoe/internal/category/dto"
	"be-kuekuekoe/internal/category/usecase"
	"be-kuekuekoe/pkg/response"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
	usecase usecase.CategoryUsecase
}

func NewCategoryHandler(uc usecase.CategoryUsecase) *CategoryHandler {
	return &CategoryHandler{usecase: uc}
}

func (h *CategoryHandler) GetAll(c *gin.Context) {
	categories, err := h.usecase.GetAll()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, categories)
}

func (h *CategoryHandler) GetByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	category, err := h.usecase.GetByID(id)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}
	response.Success(c, category)
}

func (h *CategoryHandler) Create(c *gin.Context) {

	var req dto.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid JSON")
		return
	}

	created, err := h.usecase.Create(req)
	if err != nil {
		// cek apakah error JSON (validasi)
		var validationErrors []dto.ValidationErrorResponse
		if json.Unmarshal([]byte(err.Error()), &validationErrors) == nil {
			c.JSON(http.StatusBadRequest, gin.H{"errors": validationErrors})
			return
		}

		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.SuccessCreated(c, created)
}

func (h *CategoryHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req dto.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid JSON")
		return
	}

	updated, err := h.usecase.Update(id, req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, updated)
}

func (h *CategoryHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.usecase.Delete(id); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, id)
}

func (h *CategoryHandler) GetByName(c *gin.Context) {
	name := c.Param("name")
	category, err := h.usecase.GetByName(name)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}
	response.Success(c, category)
}
