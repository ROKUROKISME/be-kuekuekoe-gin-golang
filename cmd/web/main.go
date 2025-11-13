package main

import (
	"be-kuekuekoe/internal/config"
	"fmt"
)

func main() {
	viperConfig := config.NewViper()

	log := config.NewLogger(viperConfig)
	db := config.NewDatabase(viperConfig, log)
	app := config.NewGin(viperConfig)
	validate := config.NewValidator(viperConfig)
	redis := config.NewRedis(viperConfig)

	config.Bootstrap(&config.BootstrapConfig{
		DB:       db,
		App:      app,
		Log:      log,
		Validate: validate,
		Config:   viperConfig,
		Redis:    redis,
	})

	webPort := viperConfig.GetInt("web.port")
	err := app.Run(fmt.Sprintf(":%d", webPort))
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
