package configmanager

import "github.com/spf13/viper"

type GlobalConfig struct {
	Database DatabaseConfig `mapstructure:"database"`
	Chap     ChapConfig     `mapstructure:"chap"`
}

type DatabaseConfig struct {
	User     string `mapstructure:"USER"`
	Password string `mapstructure:"PASSWORD"`
	Host     string `mapstructure:"HOST"`
	Port     string `mapstructure:"PORT"`
	Name     string `mapstructure:"NAME"`
}

type ChapConfig struct {
	APIKey        string `mapstructure:"API_KEY"`
	BaseURL       string `mapstructure:"BASE_URL"`
	WebhookSecret string `mapstructure:"WEBHOOK_SECRET"`
}

var EnvFilePath = ".env"

func LoadConfig() (*GlobalConfig, error) {
	viper.SetConfigFile(EnvFilePath)
	viper.SetConfigType("env")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var config GlobalConfig
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil
}
