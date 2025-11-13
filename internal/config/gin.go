package config

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

// NewGin membuat instance *gin.Engine dengan konfigurasi dari Viper
func NewGin(config *viper.Viper) *gin.Engine {
	// Tentukan mode (release/debug/test)
	appEnv := config.GetString("app.env")
	switch appEnv {
	case "production":
		gin.SetMode(gin.ReleaseMode)
	case "test":
		gin.SetMode(gin.TestMode)
	default:
		gin.SetMode(gin.DebugMode)
	}

	// Buat instance baru
	router := gin.New()

	// Tambahkan middleware
	router.Use(gin.Logger())   // log request
	router.Use(gin.Recovery()) // tangani panic otomatis

	// Middleware custom untuk error handler
	router.Use(ErrorHandlerMiddleware())

	return router
}

// ErrorHandlerMiddleware menangani error agar format JSON seragam
func ErrorHandlerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next() // jalankan handler berikutnya

		// Tangani error jika ada
		if len(c.Errors) > 0 {
			err := c.Errors.Last()
			code := http.StatusInternalServerError

			// Kalau error punya status (misal dari abort)
			if c.Writer.Status() != http.StatusOK {
				code = c.Writer.Status()
			}

			c.JSON(code, gin.H{
				"errors": err.Error(),
			})
		}
	}
}
