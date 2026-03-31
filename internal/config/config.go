package config

import (
	"github.com/spf13/viper"
)

type Config struct {
	Port        string
	DatabaseDSN string
}

func Load() *Config {
	viper.SetDefault("PORT", "8080")
	viper.SetDefault("DATABASE_DSN", "fintech.db")
	viper.AutomaticEnv()

	return &Config{
		Port:        viper.GetString("PORT"),
		DatabaseDSN: viper.GetString("DATABASE_DSN"),
	}
}
