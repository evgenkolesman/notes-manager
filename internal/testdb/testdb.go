// Package testdb gives integration tests a real Postgres in a container.
package testdb

import (
	"context"
	"log"
	"notes-manager/migrations"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

var (
	container *postgres.PostgresContainer
	// the database starts once, and only when a test asks for it
	start = sync.OnceValues(startPostgres)
)

// Run runs the tests of a package and then removes the databases. Call it from TestMain.
func Run(m *testing.M) int {
	code := m.Run()
	if err := testcontainers.TerminateContainer(container); err != nil {
		log.Println("remove the database:", err)
	}
	if err := testcontainers.TerminateContainer(dynamoContainer); err != nil {
		log.Println("remove DynamoDB:", err)
	}
	return code
}

// Pool returns connections to the database with no notes in it.
func Pool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url, err := start()
	require.NoError(t, err, "start the database")
	pool, err := pgxpool.New(t.Context(), url)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	_, err = pool.Exec(t.Context(), `TRUNCATE notes`)
	require.NoError(t, err)
	return pool
}

// ClosedPool returns a pool that fails every call, as a lost database would.
func ClosedPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := Pool(t)
	pool.Close()
	return pool
}

// useDockerSocket must run before the first container. Docker is reached over TCP (it runs in WSL), and
// testcontainers on Windows would then mount the Windows pipe into its cleanup container.
// The daemon runs Linux, so its socket is at the usual place.
func useDockerSocket() {
	if os.Getenv("TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE") == "" {
		os.Setenv("TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE", "/var/run/docker.sock")
	}
}

func startPostgres() (string, error) {
	useDockerSocket()
	ctx := context.Background()
	var err error
	container, err = postgres.Run(ctx, "postgres:14.9",
		postgres.WithDatabase("notes"),
		postgres.WithUsername("notes"),
		postgres.WithPassword("notes"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		return "", err
	}
	url, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return "", err
	}
	// the schema is made by the same code as in the application
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return "", err
	}
	defer pool.Close()
	return url, migrations.Up(ctx, pool)
}
