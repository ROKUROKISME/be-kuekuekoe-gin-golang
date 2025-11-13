package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"be-kuekuekoe/internal/customer/dto"
	"be-kuekuekoe/internal/customer/usecase"
	"be-kuekuekoe/pkg/response"

	"github.com/gin-gonic/gin"
)

type CustomerHandler struct {
	usecase usecase.CustomerUsecase
}

func NewCustomerHandler(uc usecase.CustomerUsecase) *CustomerHandler {
	return &CustomerHandler{usecase: uc}
}

func (h *CustomerHandler) GetAll(c *gin.Context) {

	users, err := h.usecase.GetAll()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, users)
}

func (h *CustomerHandler) GetByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	customer, err := h.usecase.GetByID(id)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}
	response.Success(c, customer)
}

func (h *CustomerHandler) Create(c *gin.Context) {

	var req dto.CreateCustomerRequest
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

func (h *CustomerHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req dto.UpdateCustomerRequest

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

func (h *CustomerHandler) Delete(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.usecase.Delete(id); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, id)
}

func (h *CustomerHandler) GetByName(c *gin.Context) {
	name := c.Param("name")
	customer, err := h.usecase.GetByName(name)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}
	response.Success(c, customer)
}
