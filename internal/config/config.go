// Package config takes the settings of the application from environment variables.
package config

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	HTTPPort    string
	HTTPHost    string
	LLMBaseURL  string
	LLMModel    string
}

// Load reads the environment. A .env file in the working directory, if there is one, fills in only
// the variables that are not set yet: what the terminal, the IDE or the server has set wins.
func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("read .env: %w", err)
	}

	config := Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),              // required: it holds a password
		HTTPPort:    cmp.Or(os.Getenv("HTTP_PORT"), "8090"), // optional: has a default
		HTTPHost:    cmp.Or(os.Getenv("HTTP_HOST"), "localhost"),
		LLMBaseURL:  cmp.Or(os.Getenv("LLM_BASE_URL"), "http://localhost:11434/v1"),
		LLMModel:    cmp.Or(os.Getenv("LLM_MODEL"), "qwen3:4b"),
	}
	if config.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is not set: copy .env.example to .env")
	}
	return config, nil
}
