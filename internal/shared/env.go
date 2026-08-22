package shared

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Env struct {
	Port          string
	WeatherAPIKey string
}

func NewEnv() (*Env, error) {
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	apiKey := os.Getenv("WEATHER_API_KEY")
	if apiKey == "" {
		return nil, errors.New("WEATHER_API_KEY is required")
	}

	return &Env{
		Port:          port,
		WeatherAPIKey: apiKey,
	}, nil
}
