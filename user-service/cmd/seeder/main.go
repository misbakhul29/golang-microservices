package main

import (
	"github.com/google/uuid"
	"github.com/misbakhul29/user-service/internal/config"
	"github.com/misbakhul29/user-service/internal/logger"
	"github.com/misbakhul29/user-service/internal/models"
)

func main() {
	err := config.InitDB()
	if err != nil {
		logger.Log.Fatal("Database", "Failed to initialize database: "+err.Error())
	}

	uid := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	fullName := "John Doe"
	bio := "Software Engineer at TechCorp"
	avatar := "https://example.com/avatar.jpg"
	
	// 1. Seed Profile
	profile := models.Profile{
		UserID:    uid,
		Username:  "johndoe",
		FullName:  &fullName,
		Bio:       &bio,
		AvatarURL: &avatar,
	}

	err = config.DB.Create(&profile).Error
	if err != nil {
		logger.Log.Error("Seeder", "Failed to seed profile: "+err.Error())
		return
	}

	// 2. Seed Preference
	pref := models.UserPreference{
		UserID:   uid,
		Language: "id",
		Timezone: "Asia/Jakarta",
		DarkMode: true,
	}
	config.DB.Create(&pref)

	// 3. Seed Addresses
	addrLine2 := "Apt 4B"
	addresses := []models.Address{
		{
			UserID:        uid,
			Label:         "Rumah",
			RecipientName: "John Doe",
			PhoneNumber:   "+6281234567890",
			AddressLine1:  "Jl. Sudirman No. 1",
			AddressLine2:  &addrLine2,
			City:          "Jakarta Pusat",
			Province:      "DKI Jakarta",
			PostalCode:    "10220",
			Country:       "Indonesia",
			IsDefault:     true,
		},
		{
			UserID:        uid,
			Label:         "Kantor",
			RecipientName: "John Office",
			PhoneNumber:   "+6281234567890",
			AddressLine1:  "Gedung TechCorp Lt 5",
			City:          "Jakarta Selatan",
			Province:      "DKI Jakarta",
			PostalCode:    "12190",
			Country:       "Indonesia",
			IsDefault:     false,
		},
	}
	config.DB.Create(&addresses)

	// 4. Seed Social Links
	socials := []models.SocialLink{
		{
			UserID:   uid,
			Platform: "github",
			URL:      "https://github.com/johndoe",
		},
		{
			UserID:   uid,
			Platform: "linkedin",
			URL:      "https://linkedin.com/in/johndoe",
		},
	}
	config.DB.Create(&socials)

	logger.Log.Info("Seeder", "Database seeding completed successfully for user: "+uid.String())
}
