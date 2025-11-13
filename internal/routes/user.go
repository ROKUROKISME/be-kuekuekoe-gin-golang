package routes

import (
	"be-kuekuekoe/internal/middleware"
	"be-kuekuekoe/internal/user/delivery/http"
	userUsecace "be-kuekuekoe/internal/user/usecase"

	"github.com/gin-gonic/gin"
)

// func UserRoutes(router *gin.Engine, userUC usecase.UserUsecase) {
// 	userHandler := http.NewUserHandler(userUC)

// 	userGroup := router.Group("/users", middleware.AuthMiddleware(&redis.Client{}))
// 	{
// 		userGroup.GET("", middleware.RoleMiddleware("Admin"), userHandler.GetAll)
// 		userGroup.GET("/:id", middleware.RoleMiddleware("Admin"), userHandler.GetByID)
// 		userGroup.GET("/search", middleware.RoleMiddleware("Admin"), userHandler.GetByName)

//			userGroup.POST("/", middleware.RoleMiddleware("Admin"), userHandler.Create)
//			userGroup.PATCH("/:id", middleware.RoleMiddleware("Admin"), userHandler.Update)
//			userGroup.DELETE("/:id", middleware.RoleMiddleware("Admin"), userHandler.Delete)
//		}
//	}
func UserRoutes(router gin.IRoutes, userUC userUsecace.UserUsecase) {

	// userHandler := http.NewUserHandler(userUC, validator)
	userHandler := http.NewUserHandler(userUC)

	router.GET("", middleware.RoleMiddleware("SU", "Admin"), userHandler.GetAll)
	router.GET("/:id", middleware.RoleMiddleware("Admin"), userHandler.GetByID)
	router.GET("/search", middleware.RoleMiddleware("Admin"), userHandler.GetByName)

	router.POST("", middleware.RoleMiddleware("Admin"), userHandler.Create)
	router.PATCH("/:id", middleware.RoleMiddleware("Admin"), userHandler.Update)
	router.DELETE("/:id", middleware.RoleMiddleware("Admin"), userHandler.Delete)
}
