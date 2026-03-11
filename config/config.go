package config

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

func LoadConfig() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env not found; relying on environment variables")
	}
	viper.AutomaticEnv()
}
