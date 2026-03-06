package config

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/joho/godotenv"
)

const insecureDefaultEncryptionKey = "bagu-assistant-default-key-32b!"

type Config struct {
	DBType        string // "sqlite" or "mysql"
	DBHost        string
	DBPort        string
	DBUser        string
	DBPassword    string
	DBName        string
	DBPath        string // SQLite file path
	ServerHost    string
	ServerPort    string
	MinimaxKey    string
	APIKey        string
	EncryptionKey string
}

var AppConfig Config

func Load() error {
	godotenv.Load()

	AppConfig = Config{
		DBType:        getEnv("DB_TYPE", "sqlite"),
		DBHost:        getEnv("DB_HOST", "127.0.0.1"),
		DBPort:        getEnv("DB_PORT", "3306"),
		DBUser:        getEnv("DB_USER", "root"),
		DBPassword:    getEnv("DB_PASSWORD", ""),
		DBName:        getEnv("DB_NAME", "bagu_assistant"),
		DBPath:        getEnv("DB_PATH", defaultSQLitePath()),
		ServerHost:    getEnv("SERVER_HOST", "127.0.0.1"),
		ServerPort:    getEnv("SERVER_PORT", "8080"),
		MinimaxKey:    getEnv("MINIMAX_API_KEY", ""),
		APIKey:        getEnv("APP_API_KEY", ""),
		EncryptionKey: getEnv("ENCRYPTION_KEY", ""),
	}

	// Desktop mode: auto-generate secrets if not set
	if strings.TrimSpace(AppConfig.APIKey) == "" {
		AppConfig.APIKey = generateRandomToken(32)
	}
	if strings.TrimSpace(AppConfig.EncryptionKey) == "" || AppConfig.EncryptionKey == insecureDefaultEncryptionKey {
		AppConfig.EncryptionKey = loadOrCreatePersistentKey()
	}

	// MySQL mode still requires DB_PASSWORD
	if AppConfig.DBType == "mysql" && strings.TrimSpace(AppConfig.DBPassword) == "" {
		return fmt.Errorf("MySQL mode requires DB_PASSWORD")
	}

	return nil
}

func DSN() string {
	c := AppConfig
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName)
}

func IsSQLite() bool {
	return strings.EqualFold(AppConfig.DBType, "sqlite")
}

func defaultSQLitePath() string {
	dir := dataDir()
	_ = os.MkdirAll(dir, 0o755)
	return filepath.Join(dir, "bagu_assistant.db")
}

func dataDir() string {
	if runtime.GOOS == "windows" {
		appData := os.Getenv("APPDATA")
		if appData != "" {
			return filepath.Join(appData, "BaguAssistant")
		}
		return filepath.Join(os.Getenv("USERPROFILE"), "AppData", "Roaming", "BaguAssistant")
	}
	if runtime.GOOS == "darwin" {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, "Library", "Application Support", "BaguAssistant")
	}
	// Linux: XDG_DATA_HOME or ~/.local/share
	xdg := os.Getenv("XDG_DATA_HOME")
	if xdg != "" {
		return filepath.Join(xdg, "BaguAssistant")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "BaguAssistant")
}

func generateRandomToken(length int) string {
	b := make([]byte, length)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)[:length]
}

// loadOrCreatePersistentKey reads a persistent encryption key from the data
// directory so that encrypted API keys survive application restarts.
func loadOrCreatePersistentKey() string {
	dir := dataDir()
	keyFile := filepath.Join(dir, ".encryption_key")
	data, err := os.ReadFile(keyFile)
	if err == nil {
		key := strings.TrimSpace(string(data))
		if len(key) >= 32 {
			return key
		}
	}
	key := generateRandomToken(64)
	_ = os.MkdirAll(dir, 0o755)
	if err := os.WriteFile(keyFile, []byte(key), 0o600); err != nil {
		log.Printf("Warning: could not persist encryption key: %v", err)
	}
	return key
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
