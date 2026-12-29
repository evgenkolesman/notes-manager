package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// emptyProject moves the test into an empty directory and removes the variables, for this test only.
func emptyProject(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	for _, name := range []string{"DATABASE_URL", "HTTP_HOST", "HTTP_PORT", "LLM_BASE_URL", "LLM_MODEL", "POSTGRES_PORT",
		"STORAGE", "DYNAMODB_ENDPOINT", "DYNAMODB_TABLE"} {
		t.Setenv(name, "") // remembers the old value and brings it back after the test
		require.NoError(t, os.Unsetenv(name))
	}
}

func writeDotEnv(t *testing.T, content string) {
	t.Helper()
	require.NoError(t, os.WriteFile(".env", []byte(content), 0o600))
}

func TestLoadReadsDotEnv(t *testing.T) {
	emptyProject(t)
	writeDotEnv(t, "POSTGRES_PORT=5999\n"+
		"DATABASE_URL=postgres://u@localhost:${POSTGRES_PORT}/db\n"+
		"HTTP_PORT=9000\n")

	config, err := Load()

	require.NoError(t, err)
	assert.Equal(t, "postgres://u@localhost:5999/db", config.DatabaseURL)
	assert.Equal(t, "9000", config.HTTPPort)
}

func TestEnvironmentWinsOverDotEnv(t *testing.T) {
	emptyProject(t)
	writeDotEnv(t, "DATABASE_URL=postgres://from-file\n")
	t.Setenv("DATABASE_URL", "postgres://from-environment")

	config, err := Load()

	require.NoError(t, err)
	assert.Equal(t, "postgres://from-environment", config.DatabaseURL)
}

func TestDotEnvIsNotRequired(t *testing.T) {
	emptyProject(t)
	t.Setenv("DATABASE_URL", "postgres://from-environment")

	config, err := Load()

	require.NoError(t, err)
	assert.Equal(t, "localhost", config.HTTPHost)
	assert.Equal(t, "8090", config.HTTPPort)
	assert.Equal(t, "http://localhost:11434/v1", config.LLMBaseURL)
	assert.Equal(t, "qwen3:4b", config.LLMModel)
}

func TestDatabaseURLIsRequired(t *testing.T) {
	emptyProject(t)

	_, err := Load()

	assert.ErrorContains(t, err, "DATABASE_URL is not set")
}

func TestPostgresIsTheDefaultStorage(t *testing.T) {
	emptyProject(t)
	t.Setenv("DATABASE_URL", "postgres://from-environment")

	config, err := Load()

	require.NoError(t, err)
	assert.Equal(t, Postgres, config.Storage)
	assert.Equal(t, "http://localhost:8010", config.DynamoDBEndpoint)
	assert.Equal(t, "notes", config.DynamoDBTable)
}

func TestDynamoDBNeedsNoDatabaseURL(t *testing.T) {
	emptyProject(t)
	t.Setenv("STORAGE", "dynamodb")
	t.Setenv("DYNAMODB_ENDPOINT", "http://elsewhere:8000")
	t.Setenv("DYNAMODB_TABLE", "other")

	config, err := Load()

	require.NoError(t, err)
	assert.Equal(t, DynamoDB, config.Storage)
	assert.Equal(t, "http://elsewhere:8000", config.DynamoDBEndpoint)
	assert.Equal(t, "other", config.DynamoDBTable)
}

func TestUnknownStorageIsAnError(t *testing.T) {
	emptyProject(t)
	t.Setenv("DATABASE_URL", "postgres://from-environment")
	t.Setenv("STORAGE", "oracle")

	_, err := Load()

	assert.ErrorContains(t, err, "oracle")
}
