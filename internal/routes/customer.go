package routes

import (
	"be-kuekuekoe/internal/customer/delivery/http"
	customerUsecase "be-kuekuekoe/internal/customer/usecase"
	"be-kuekuekoe/internal/middleware"

	"github.com/gin-gonic/gin"
)

func CustomerRoutes(router gin.IRoutes, customerUC customerUsecase.CustomerUsecase) {

	customerHandler := http.NewCustomerHandler(customerUC)

	router.GET("", middleware.RoleMiddleware("SU", "Admin"), customerHandler.GetAll)
	router.GET("/:id", middleware.RoleMiddleware("Admin"), customerHandler.GetByID)
	router.GET("/search", middleware.RoleMiddleware("Admin"), customerHandler.GetByName)

	router.POST("", middleware.RoleMiddleware("Admin"), customerHandler.Create)
	router.PATCH("/:id", middleware.RoleMiddleware("Admin"), customerHandler.Update)
	router.DELETE("/:id", middleware.RoleMiddleware("Admin"), customerHandler.Delete)
}
