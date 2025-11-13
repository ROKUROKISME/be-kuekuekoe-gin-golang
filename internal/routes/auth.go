package routes

import (
	"be-kuekuekoe/internal/auth/delivery/http"
	"be-kuekuekoe/internal/auth/usecase"
	"be-kuekuekoe/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func AuthRoutes(router *gin.Engine, authUC usecase.AuthUsecase) {

	authHandler := http.NewAuthHandler(authUC)

	authGroup := router.Group("/auth")
	{
		authGroup.POST("/login", authHandler.Authenticate)

		authGroup := router.Group("/auth", middleware.AuthMiddleware(&redis.Client{}))
		{
			authGroup.DELETE("/logout", middleware.RoleMiddleware("Admin"), authHandler.Logout)
		}

	}
}
