package config

import (
	authRepository "be-kuekuekoe/internal/auth/repository"
	authUsecase "be-kuekuekoe/internal/auth/usecase"
	cakeRepository "be-kuekuekoe/internal/cake/repository"
	cakeUsecase "be-kuekuekoe/internal/cake/usecase"
	categoryRepository "be-kuekuekoe/internal/category/repository"
	categoryUsecase "be-kuekuekoe/internal/category/usecase"
	customerRepository "be-kuekuekoe/internal/customer/repository"
	customerUsecase "be-kuekuekoe/internal/customer/usecase"
	"be-kuekuekoe/internal/infra/db"
	"be-kuekuekoe/internal/middleware"
	"be-kuekuekoe/internal/routes"
	userRepository "be-kuekuekoe/internal/user/repository"
	userUsecase "be-kuekuekoe/internal/user/usecase"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	DB       *gorm.DB
	App      *gin.Engine
	Log      *logrus.Logger
	Validate *validator.Validate
	Config   *viper.Viper
	Redis    *redis.Client
}

func Bootstrap(config *BootstrapConfig) {

	// ✅ Assign DB ke package global agar handler bisa pakai
	db.DB = config.DB

	// setup repositories
	userRepository := userRepository.NewUserRepository(config.DB, config.Log, config.Redis)
	customerRepository := customerRepository.NewUserRepository(config.DB, config.Log, config.Redis)
	categoryRepository := categoryRepository.NewCategoryRepository(config.DB, config.Log, config.Redis)
	cakeRepository := cakeRepository.NewCakeRepository(config.DB, config.Log, config.Redis)
	authRepository := authRepository.NewAuthRepository(config.DB, config.Redis)

	// setup use cases
	userUseCase := userUsecase.NewUserUsecase(userRepository, config.Log, config.Redis, config.Validate)
	customerUseCase := customerUsecase.NewUserUsecase(customerRepository, config.Log, config.Redis, config.Validate)
	categoryUseCase := categoryUsecase.NewCategoryUsecase(categoryRepository, config.Log, config.Redis, config.Validate)
	cakeUseCase := cakeUsecase.NewCakeUsecase(cakeRepository, config.Log, config.Redis, config.Validate)
	authUseCase := authUsecase.NewAuthUsecase(authRepository, config.Redis)

	// setup middleware
	authMiddleware := middleware.AuthMiddleware(config.Redis)

	// setup handler atau controller
	// userHandler := userHandler.NewUserHandler(userUseCase, config.Validate)

	routeConfig := routes.RouteConfig{
		App:            config.App,
		UserUC:         userUseCase,
		CustomerUC:     customerUseCase,
		CategoryUC:     categoryUseCase,
		CakeUC:         cakeUseCase,
		AuthUC:         authUseCase,
		AuthMiddleware: authMiddleware,
	}

	routeConfig.Setup()

}
