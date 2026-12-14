package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	TelegramToken  string
	Debug          bool
	OpenWeatherKey string
}

func Load() (*Config, error) {
	cfg := &Config{
		TelegramToken:  os.Getenv("TELEGRAM_TOKEN"),
		OpenWeatherKey: os.Getenv("OPEN_WEATHER_KEY"),
	}
	if cfg.TelegramToken == "" {
		return nil, errors.New("TELEGRAM_TOKEN is required")
	}
	if cfg.OpenWeatherKey == "" {
		return nil, errors.New("OPEN_WEATHER_KEY is required")
	}
	debugStr := strings.ToLower(os.Getenv("DEBUG"))
	if debugStr == "" {
		return nil, errors.New("DEBUG is required")
	}
	debug, err := strconv.ParseBool(debugStr)
	if err != nil {
		return nil, err
	}
	cfg.Debug = debug
	return cfg, nil
}
