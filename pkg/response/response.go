package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type APIResponse struct {
	Data    interface{} `json:"data"`
	Message string      `json:"message"`
	Source  string      `json:"source"`
	Status  bool        `json:"status"`
}

//	func Success(c *gin.Context, status int, message string, data interface{}) {
//		c.JSON(status, gin.H{
//			"message": message,
//			"data":    data,
//		})
//	}

func SuccessLogin(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, gin.H{
		"status":  true,
		"message": "Success Login",
		"token":   data,
	})
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, gin.H{
		"status":  true,
		"message": "Success",
		"data":    data,
	})
}

func Error(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{
		"status":  false,
		"error":   "Invalid",
		"message": message,
	})
	c.Abort()
}

func SuccessCreated(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, gin.H{
		"status":  true,
		"message": "Created successfully",
		"data":    data,
	})
}

func SuccessUpdated(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, gin.H{
		"status":  true,
		"message": "Updated successfully",
		"data":    data,
	})
}

func SuccessDeleted(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, gin.H{
		"status":  true,
		"message": "Deleted successfully",
		"data":    data,
	})
}

func ValidationError(c *gin.Context, errors map[string]string) {
	c.JSON(http.StatusBadRequest, gin.H{
		"errors": errors,
	})
}
