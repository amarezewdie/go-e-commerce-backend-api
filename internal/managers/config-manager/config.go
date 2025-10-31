package configmanager

import (
	"github.com/spf13/viper"
)

type GlobalConfig struct {
	Database DatabaseConfig
}

type DatabaseConfig struct {
	DBUser     string
	DBPassword string
	DBHost     string
	DBPort     string
	DBName     string
}

var EnvFilePath = ".env"

func LoadConfig() *GlobalConfig {
	viper.SetConfigFile(EnvFilePath)
	viper.ReadInConfig()

	viper.AutomaticEnv()

	config := &GlobalConfig{
		Database: DatabaseConfig{
			DBUser:     viper.GetString("USER"),
			DBPassword: viper.GetString("PASSWORD"),
			DBHost:     viper.GetString("HOST"),
			DBPort:     viper.GetString("DB_PORT"),
			DBName:     viper.GetString("DB_NAME"),
		},
	}
	return config
}
