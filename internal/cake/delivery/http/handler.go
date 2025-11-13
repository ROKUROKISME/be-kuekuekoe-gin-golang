package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"be-kuekuekoe/internal/cake/dto"
	"be-kuekuekoe/internal/cake/usecase"
	"be-kuekuekoe/internal/util"
	"be-kuekuekoe/pkg/response"

	"github.com/gin-gonic/gin"
)

type CakeHandler struct {
	usecase usecase.CakeUsecase
}

func NewCakeHandler(uc usecase.CakeUsecase) *CakeHandler {
	return &CakeHandler{usecase: uc}
}

func (h *CakeHandler) GetAll(c *gin.Context) {
	cakes, err := h.usecase.GetAll()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, cakes)
}

func (h *CakeHandler) GetByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	cake, err := h.usecase.GetByID(id)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}
	response.Success(c, cake)
}

func (h *CakeHandler) Create(c *gin.Context) {

	// ini kalau tidak ada file
	// var req dto.CreateCakeRequest
	// if err := c.ShouldBindJSON(&req); err != nil {
	// 	response.Error(c, http.StatusBadRequest, "Invalid JSON")
	// 	return
	// }
	fmt.Println("=== create ===")

	req, file, err := util.BindFormData[dto.CreateCakeRequest](c)

	fmt.Println(req)

	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	created, err := h.usecase.Create(req, file)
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

func (h *CakeHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	req, file, err := util.BindFormData[dto.UpdateCakeRequest](c)

	fmt.Println(req)

	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	updated, err := h.usecase.Update(id, req, file)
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

	response.SuccessUpdated(c, updated)
}

func (h *CakeHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.usecase.Delete(id); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, id)
}

func (h *CakeHandler) GetByName(c *gin.Context) {
	name := c.Query("name")

	cake, err := h.usecase.GetByName(name)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}
	response.Success(c, cake)
}
