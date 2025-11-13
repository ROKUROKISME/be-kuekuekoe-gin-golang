package routes

import (
	"be-kuekuekoe/internal/cake/delivery/http"
	cakeUsecace "be-kuekuekoe/internal/cake/usecase"
	"be-kuekuekoe/internal/middleware"

	"github.com/gin-gonic/gin"
)

func CakeRoutes(router gin.IRoutes, cakeUC cakeUsecace.CakeUsecase) {

	cakeHandler := http.NewCakeHandler(cakeUC)

	router.GET("", middleware.RoleMiddleware("SU", "Admin"), cakeHandler.GetAll)
	router.GET("/:id", middleware.RoleMiddleware("Admin"), cakeHandler.GetByID)
	router.GET("/search", middleware.RoleMiddleware("Admin"), cakeHandler.GetByName)

	router.POST("", middleware.RoleMiddleware("Admin"), cakeHandler.Create)
	router.PATCH("/:id", middleware.RoleMiddleware("Admin"), cakeHandler.Update)
	router.DELETE("/:id", middleware.RoleMiddleware("Admin"), cakeHandler.Delete)
}

func PublicCakeRoutes(router gin.IRoutes, cakeUC cakeUsecace.CakeUsecase) {

	cakeHandler := http.NewCakeHandler(cakeUC)

	router.GET("/search", cakeHandler.GetByName)
	router.GET("/:id", cakeHandler.GetByID)
	router.GET("", cakeHandler.GetAll)
}
