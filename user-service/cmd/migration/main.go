package main

import (
	"github.com/misbakhul29/user-service/internal/config"
	"github.com/misbakhul29/user-service/internal/logger"
	"github.com/misbakhul29/user-service/internal/models"
)

func main() {
	err := config.InitDB()
	if err != nil {
		logger.Log.Fatal("Database", "Failed to initialize database: "+err.Error())
	}

	err = config.DB.AutoMigrate(
		&models.Profile{},
		&models.UserPreference{},
		&models.Address{},
		&models.SocialLink{},
	)
	if err != nil {
		logger.Log.Error("Migration", "Failed to migrate database: "+err.Error())
	} else {
		logger.Log.Info("Migration", "Database migration completed")
	}
}
