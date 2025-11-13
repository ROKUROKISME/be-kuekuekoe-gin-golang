package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"be-kuekuekoe/internal/user/dto"
	"be-kuekuekoe/internal/user/usecase"
	"be-kuekuekoe/pkg/response"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	usecase usecase.UserUsecase
}

func NewUserHandler(uc usecase.UserUsecase) *UserHandler {
	return &UserHandler{usecase: uc}
}

func (h *UserHandler) GetAll(c *gin.Context) {

	users, err := h.usecase.GetAll()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, users)
}

func (h *UserHandler) GetByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	user, err := h.usecase.GetByID(id)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}
	response.Success(c, user)
}

func (h *UserHandler) Create(c *gin.Context) {

	var req dto.CreateUserRequest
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

func (h *UserHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req dto.UpdateUserRequest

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

func (h *UserHandler) Delete(c *gin.Context) {

	fmt.Println("EMNG KONTOLLLLLLLLLLLL")

	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.usecase.Delete(id); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, id)
}

func (h *UserHandler) GetByName(c *gin.Context) {
	name := c.Param("name")
	user, err := h.usecase.GetByName(name)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}
	response.Success(c, user)
}
