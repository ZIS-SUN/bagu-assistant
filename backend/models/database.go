package models

import (
	"bagu-assistant/backend/config"
	"log"
	"os"
	"strings"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var SeedAchievementsFunc func()

func InitDB() {
	var err error

	logLevel := logger.Info
	if strings.EqualFold(os.Getenv("GIN_MODE"), "release") {
		logLevel = logger.Warn
	}
	gormLogger := logger.New(log.New(os.Stdout, "\r\n", log.LstdFlags), logger.Config{
		SlowThreshold:             time.Second,
		LogLevel:                  logLevel,
		IgnoreRecordNotFoundError: true,
		Colorful:                  false,
		ParameterizedQueries:      true,
	})

	if config.IsSQLite() {
		log.Printf("Using SQLite database: %s", config.AppConfig.DBPath)
		DB, err = gorm.Open(sqlite.Open(config.AppConfig.DBPath+"?_journal_mode=WAL&_busy_timeout=5000"), &gorm.Config{
			Logger: gormLogger,
		})
	} else {
		log.Printf("Using MySQL database: %s@%s:%s/%s", config.AppConfig.DBUser, config.AppConfig.DBHost, config.AppConfig.DBPort, config.AppConfig.DBName)
		DB, err = gorm.Open(mysql.Open(config.DSN()), &gorm.Config{
			Logger: gormLogger,
		})
	}
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	if config.IsSQLite() {
		sqlDB, _ := DB.DB()
		sqlDB.SetMaxOpenConns(1)
	}

	if err = AutoMigrate(DB); err != nil {
		log.Fatal("Failed to auto-migrate:", err)
	}

	seedDefaults()
	seedLLMConfigFromLegacy()

	if SeedAchievementsFunc != nil {
		SeedAchievementsFunc()
	}
}

func seedDefaults() {
	defaults := map[string]string{
		"daily_goal":        "20",
		"default_mode":      "flashcard",
		"sound_enabled":     "true",
		"vibration_enabled": "true",
	}
	for k, v := range defaults {
		DB.Where("setting_key = ?", k).FirstOrCreate(&UserSetting{
			SettingKey:   k,
			SettingValue: v,
		})
	}
}

// seedLLMConfigFromLegacy migrates the legacy minimax_api_key to the new LLMConfig table
func seedLLMConfigFromLegacy() {
	var count int64
	DB.Model(&LLMConfig{}).Count(&count)
	if count > 0 {
		return // already has configs, skip
	}

	var setting UserSetting
	DB.Where("setting_key = ?", "minimax_api_key").First(&setting)
	if setting.SettingValue == "" {
		return // no legacy key
	}

	// Import the llm package would cause circular dependency, so we do inline encryption
	// The factory.go legacyMiniMaxProvider() handles the fallback anyway
	// Just create a placeholder config pointing to the legacy key
	DB.Create(&LLMConfig{
		Provider:    "minimax",
		ModelName:   "MiniMax-Text-01",
		Scene:       "chat",
		IsDefault:   true,
		DisplayName: "MiniMax (默认)",
	})
}
