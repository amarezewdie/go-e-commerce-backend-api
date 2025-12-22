package configmanager

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// GlobalConfig holds all app configs
type GlobalConfig struct {
	Database DatabaseConfig
	Chap     ChapConfig
	Server   ServerConfig
}

// DatabaseConfig holds database-specific configs
type DatabaseConfig struct {
	User     string
	Password string
	Host     string
	Port     string
	Name     string
}

// ChapConfig holds Chap API configs
type ChapConfig struct {
	APIKey        string
	BaseURL       string
	WebhookSecret string
}

// ServerConfig holds server-specific configs
type ServerConfig struct {
	BaseURL string
}

// LoadConfig loads the .env file and environment variables into GlobalConfig
func LoadConfig() (*GlobalConfig, error) {
	// Load .env file
	if err := godotenv.Load(".env"); err != nil {
		return nil, fmt.Errorf("error loading .env file: %w", err)
	}

	cfg := &GlobalConfig{
		Database: DatabaseConfig{
			User:     os.Getenv("USER"),
			Password: os.Getenv("PASSWORD"),
			Host:     os.Getenv("HOST"),
			Port:     os.Getenv("PORT"),
			Name:     os.Getenv("NAME"),
		},
		Chap: ChapConfig{
			APIKey:        os.Getenv("API_KEY"),
			BaseURL:       os.Getenv("BASE_URL"),
			WebhookSecret: os.Getenv("WEBHOOK_SECRET"),
		},
		Server: ServerConfig{
			BaseURL: os.Getenv("SERVER_BASE_URL"),
		},
	}

	// Debug print to verify values loaded
	fmt.Printf("Loaded DB config: User=%q, Password=%q, Host=%q, Port=%q, Name=%q\n",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Name,
	)
	fmt.Printf("Loaded Server config: BaseURL=%q\n", cfg.Server.BaseURL)

	return cfg, nil
}
