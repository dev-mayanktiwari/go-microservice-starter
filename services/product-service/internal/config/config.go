package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
}

type ServerConfig struct {
	Port string `mapstructure:"port"`
}

type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
	SSLMode  string `mapstructure:"sslmode"`
}

func LoadConfig() (*Config, error) {
	viper.SetDefault("server.port", "50052")
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", "5433")
	viper.SetDefault("database.user", "postgres")
	viper.SetDefault("database.password", "postgres")
	viper.SetDefault("database.dbname", "product_db")
	viper.SetDefault("database.sslmode", "disable")

	viper.SetEnvPrefix("PRODUCT_SERVICE")
	viper.AutomaticEnv()

	viper.BindEnv("server.port", "PRODUCT_SERVICE_PORT")
	viper.BindEnv("database.host", "PRODUCT_SERVICE_DB_HOST")
	viper.BindEnv("database.port", "PRODUCT_SERVICE_DB_PORT")
	viper.BindEnv("database.user", "PRODUCT_SERVICE_DB_USER")
	viper.BindEnv("database.password", "PRODUCT_SERVICE_DB_PASSWORD")
	viper.BindEnv("database.dbname", "PRODUCT_SERVICE_DB_NAME")
	viper.BindEnv("database.sslmode", "PRODUCT_SERVICE_DB_SSLMODE")

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		log.Printf("Error unmarshaling config: %v", err)
		return nil, err
	}

	return &config, nil
}