package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerAddress string `env:"SERVER_ADDRESS"`
	OpenRouterApiKey string `env:"OPENROUTER_API_KEY"`
	ModelName string `env:"MODEL_NAME"`
}

func NewConfig() *Config {
	return &Config{}
}

func (c *Config) Init() {
	if err := godotenv.Load(); err != nil {
		log.Fatal(err)
	}
	c.ServerAddress, _ = os.LookupEnv("SERVER_ADDRESS")
	c.OpenRouterApiKey, _ = os.LookupEnv("OPENROUTER_API_KEY")
	c.ModelName, _ = os.LookupEnv("MODEL_NAME")
}