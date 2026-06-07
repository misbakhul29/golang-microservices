package main

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/misbakhul29/auth-service/internal/config"
	"github.com/misbakhul29/auth-service/internal/logger"
	"github.com/misbakhul29/auth-service/internal/models"
	"github.com/misbakhul29/auth-service/internal/utils"
)

func main() {
	err := config.InitDB()
	if err != nil {
		panic("Failed to initialize database: " + err.Error())
	}

	logger.Log.Info("seeder", "Running database seeder for auth-service...")

	uid := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	user := models.User{
		ID:            uid,
		Email:         "jhon.doe@mail.com",
		EmailVerified: true,
		Status:        models.UserStatusActive,
	}

	if err := config.DB.Create(&user).Error; err != nil {
		logger.Log.Error("seeder", "Failed to seed user: "+err.Error())
		return
	}

	hash, err := utils.HashPassword("password123", config.Cfg.UsrPassSalt)
	if err != nil {
		panic("failed to hash password: " + err.Error())
	}

	cred := models.PasswordCredential{
		UserID:       uid,
		PasswordHash: hash,
	}

	if err := config.DB.Create(&cred).Error; err != nil {
		logger.Log.Error("seeder", "Failed to seed password credential: "+err.Error())
		return
	}

	logger.Log.Info("seeder", "Database seeder completed successfully for identity: "+uid.String())
	fmt.Println("Seeder completed.")
}
