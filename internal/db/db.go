package db

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"github.com/yashng7/modmail-plus/internal/config"
	"github.com/yashng7/modmail-plus/internal/logger"
	"go.uber.org/zap"
)

var DB *gorm.DB

func Init(cfg config.Config) {
	dsn := "host=" + cfg.DBHost +
		" user=" + cfg.DBUser +
		" password=" + cfg.DBPass +
		" dbname=" + cfg.DBName +
		" port=" + cfg.DBPort +
		" sslmode=disable TimeZone=UTC"

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Error("Failed to connect to database", zap.Error(err))
		panic("database connection failed")
	}

	logger.Info("Database connected successfully!")
}