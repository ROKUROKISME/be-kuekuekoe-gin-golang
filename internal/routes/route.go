package routes

import (
	authUsecase "be-kuekuekoe/internal/auth/usecase"
	cakeUsecace "be-kuekuekoe/internal/cake/usecase"
	categoryUsecace "be-kuekuekoe/internal/category/usecase"
	customerUsecace "be-kuekuekoe/internal/customer/usecase"
	userUsecace "be-kuekuekoe/internal/user/usecase"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type RouteConfig struct {
	App            *gin.Engine
	UserUC         userUsecace.UserUsecase
	CustomerUC     customerUsecace.CustomerUsecase
	CategoryUC     categoryUsecace.CategoryUsecase
	CakeUC         cakeUsecace.CakeUsecase
	AuthUC         authUsecase.AuthUsecase
	AuthMiddleware gin.HandlerFunc
}

func (r *RouteConfig) Setup() {

	// 🔧 Middleware CORS
	r.App.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PATCH", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// 🔹 Public routes ini tidak dilindungi
	AuthRoutes(r.App, r.AuthUC)
	r.App.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "UP"})
	})

	// 🔹 Static files (biar gambar bisa diakses)
	r.App.Static("/uploads", "./uploads")

	protected := r.App.Group("/api/v1")
	PublicCakeRoutes(protected.Group("/public/cake"), r.CakeUC)
	PublicCategoryRoutes(protected.Group("/public/category"), r.CategoryUC)
	// 🔹 Protected routes (pakai middleware)
	protected.Use(r.AuthMiddleware)
	// dibawah ini pake middleware
	UserRoutes(protected.Group("/users"), r.UserUC)
	CustomerRoutes(protected.Group("/customer"), r.CustomerUC)
	CategoryRoutes(protected.Group("/category"), r.CategoryUC)
	CakeRoutes(protected.Group("/cake"), r.CakeUC)

}
