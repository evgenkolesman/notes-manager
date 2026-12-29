package migrations_test

import (
	"notes-manager/internal/testdb"
	"notes-manager/migrations"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	os.Exit(testdb.Run(m))
}

func count(t *testing.T, pool *pgxpool.Pool, query string) int {
	t.Helper()
	var result int
	require.NoError(t, pool.QueryRow(t.Context(), query).Scan(&result))
	return result
}

// applied is how many migrations the database remembers.
const applied = `SELECT count(*) FROM goose_db_version WHERE version_id > 0`

func TestUpTwiceAppliesOnce(t *testing.T) {
	pool := testdb.Pool(t) // the first Up has been made by testdb, on an empty database

	require.NoError(t, migrations.Up(t.Context(), pool))

	assert.Equal(t, 2, count(t, pool, applied))
	assert.Equal(t, 0, count(t, pool, `SELECT count(*) FROM notes`), "the samples are not inserted again")
}

// A database made before goose: it has the table and the data, but no list of versions.
func TestUpTakesOverDatabaseMadeBefore(t *testing.T) {
	pool := testdb.Pool(t)
	_, err := pool.Exec(t.Context(),
		`INSERT INTO notes (id, title, content, format) VALUES (gen_random_uuid(), 'своя', '', 'text')`)
	require.NoError(t, err)
	_, err = pool.Exec(t.Context(), `DROP TABLE goose_db_version`)
	require.NoError(t, err)

	require.NoError(t, migrations.Up(t.Context(), pool))

	assert.Equal(t, 2, count(t, pool, applied))
	assert.Equal(t, 5, count(t, pool, `SELECT count(*) FROM notes`), "the own note and four samples")
}

// The application only goes up; this keeps the Down parts of the files working.
func TestDownAndUpAgain(t *testing.T) {
	pool := testdb.Pool(t)
	db := stdlib.OpenDBFromPool(pool)
	t.Cleanup(func() { _ = db.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, db, os.DirFS("."))
	require.NoError(t, err)

	_, err = provider.DownTo(t.Context(), 0)
	require.NoError(t, err)
	_, err = provider.Up(t.Context())
	require.NoError(t, err)

	assert.Equal(t, 2, count(t, pool, applied))
}
