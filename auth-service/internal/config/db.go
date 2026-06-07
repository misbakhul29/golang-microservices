package config

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() error {
	var err error
	DB, err = gorm.Open(postgres.Open(Cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		return err
	} else {
		return nil
	}
}
