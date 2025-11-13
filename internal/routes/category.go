package routes

import (
	"be-kuekuekoe/internal/category/delivery/http"
	categoryUsecace "be-kuekuekoe/internal/category/usecase"
	"be-kuekuekoe/internal/middleware"

	"github.com/gin-gonic/gin"
)

func CategoryRoutes(router gin.IRoutes, categoryUC categoryUsecace.CategoryUsecase) {

	categoryHandler := http.NewCategoryHandler(categoryUC)

	router.GET("", middleware.RoleMiddleware("SU", "Admin"), categoryHandler.GetAll)
	router.GET("/:id", middleware.RoleMiddleware("Admin"), categoryHandler.GetByID)
	router.GET("/search", middleware.RoleMiddleware("Admin"), categoryHandler.GetByName)

	router.POST("", middleware.RoleMiddleware("Admin"), categoryHandler.Create)
	router.PATCH("/:id", middleware.RoleMiddleware("Admin"), categoryHandler.Update)
	router.DELETE("/:id", middleware.RoleMiddleware("Admin"), categoryHandler.Delete)
}

func PublicCategoryRoutes(router gin.IRoutes, categoryUC categoryUsecace.CategoryUsecase) {

	categoryHandler := http.NewCategoryHandler(categoryUC)

	router.GET("/search", categoryHandler.GetByName)
	router.GET("/:id", categoryHandler.GetByID)
	router.GET("", categoryHandler.GetAll)
}
