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
	viper.SetDefault("server.port", "50053")
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", "5434")
	viper.SetDefault("database.user", "postgres")
	viper.SetDefault("database.password", "postgres")
	viper.SetDefault("database.dbname", "order_db")
	viper.SetDefault("database.sslmode", "disable")

	viper.SetEnvPrefix("ORDER_SERVICE")
	viper.AutomaticEnv()

	viper.BindEnv("server.port", "ORDER_SERVICE_PORT")
	viper.BindEnv("database.host", "ORDER_SERVICE_DB_HOST")
	viper.BindEnv("database.port", "ORDER_SERVICE_DB_PORT")
	viper.BindEnv("database.user", "ORDER_SERVICE_DB_USER")
	viper.BindEnv("database.password", "ORDER_SERVICE_DB_PASSWORD")
	viper.BindEnv("database.dbname", "ORDER_SERVICE_DB_NAME")
	viper.BindEnv("database.sslmode", "ORDER_SERVICE_DB_SSLMODE")

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		log.Printf("Error unmarshaling config: %v", err)
		return nil, err
	}

	return &config, nil
}