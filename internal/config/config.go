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
	DatabaseURL      string
	HTTPPort         string
	HTTPHost         string
	LLMBaseURL       string
	LLMModel         string
	Storage          Storage
	DynamoDBEndpoint string
	DynamoDBTable    string
}

// Load reads the environment. A .env file in the working directory, if there is one, fills in only
// the variables that are not set yet: what the terminal, the IDE or the server has set wins.
func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("read .env: %w", err)
	}

	config := Config{
		DatabaseURL:      os.Getenv("DATABASE_URL"),              // required: it holds a password
		HTTPPort:         cmp.Or(os.Getenv("HTTP_PORT"), "8090"), // optional: has a default
		HTTPHost:         cmp.Or(os.Getenv("HTTP_HOST"), "localhost"),
		LLMBaseURL:       cmp.Or(os.Getenv("LLM_BASE_URL"), "http://localhost:11434/v1"),
		DynamoDBEndpoint: cmp.Or(os.Getenv("DYNAMODB_ENDPOINT"), "http://localhost:8010"),
		Storage:          Storage(cmp.Or(os.Getenv("STORAGE"), "postgres")),
		DynamoDBTable:    cmp.Or(os.Getenv("DYNAMODB_TABLE"), "notes"),
		LLMModel:         cmp.Or(os.Getenv("LLM_MODEL"), "qwen3:4b"),
	}

	switch config.Storage {
	case Postgres:
		if config.DatabaseURL == "" {
			return Config{}, errors.New("DATABASE_URL is not set: copy .env.example to .env")
		}
	case DynamoDB:
	default:
		return Config{}, fmt.Errorf("unknown STORAGE %q", config.Storage)
	}

	return config, nil
}

type Storage string

const (
	Postgres Storage = "postgres"
	DynamoDB Storage = "dynamodb"
)
