package main

import (
	"fmt"

	"github.com/misbakhul29/auth-service/internal/config"
	"github.com/misbakhul29/auth-service/internal/logger"
	"github.com/misbakhul29/auth-service/internal/models"
)

func main() {
	err := config.InitDB()
	if err != nil {
		panic("Failed to initialize database: " + err.Error())
	}

	logger.Log.Info("migration", "Running database migrations for auth-service...")

	err = config.DB.AutoMigrate(
		&models.User{},
		&models.UserMetadata{},
		&models.Account{},
		&models.PasswordCredential{},
		&models.PasskeyCredential{},
		&models.Session{},
		&models.Verification{},
		&models.LoginHistory{},
		&models.Role{},
		&models.UserRole{},
	)

	if err != nil {
		logger.Log.Error("Migration", "Failed to migrate database: "+err.Error())
	} else {
		logger.Log.Info("migration", "Database migrations completed successfully")
		fmt.Println("Migration completed.")
	}
}
