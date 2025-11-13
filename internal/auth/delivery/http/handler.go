package http

import (
	"be-kuekuekoe/internal/auth/dto"
	"be-kuekuekoe/internal/auth/usecase"
	"be-kuekuekoe/pkg/response"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	usecase usecase.AuthUsecase
}

func NewAuthHandler(uc usecase.AuthUsecase) *AuthHandler {
	return &AuthHandler{usecase: uc}
}

func (h *AuthHandler) Authenticate(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid JSON")
		return
	}

	token, err := h.usecase.Authenticate(req.Username, req.Password)

	fmt.Println(token)

	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}

	response.SuccessLogin(c, "Login berhasil", token)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	var req dto.LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid JSON")
		return
	}
	err := h.usecase.Logout(req.Username)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}

	response.Success(c, "Anda berhasil logut")
}
