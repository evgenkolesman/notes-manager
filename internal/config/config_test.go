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
	for _, name := range []string{"DATABASE_URL", "HTTP_PORT", "POSTGRES_PORT"} {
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
	assert.Equal(t, Config{DatabaseURL: "postgres://u@localhost:5999/db", HTTPPort: "9000"}, config)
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
	assert.Equal(t, "8090", config.HTTPPort)
}

func TestDatabaseURLIsRequired(t *testing.T) {
	emptyProject(t)

	_, err := Load()

	assert.ErrorContains(t, err, "DATABASE_URL is not set")
}
