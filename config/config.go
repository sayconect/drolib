package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Stage string
}

func SetUp() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
		os.Exit(0)
	}
	return &Config{Stage: os.Getenv("STAGE")}
}
