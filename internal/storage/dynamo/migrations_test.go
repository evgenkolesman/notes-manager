package dynamo_test

import (
	"notes-manager/internal/note"
	"notes-manager/internal/storage/dynamo"
	"notes-manager/internal/storage/postgres"
	"notes-manager/internal/testdb"
	"notes-manager/migrations"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var firstSample = uuid.MustParse("01900000-0000-7000-8000-000000000001")

// The application calls Migrate at every start.
func TestMigrateRunsEveryStepOnce(t *testing.T) {
	client, table := testdb.DynamoDB(t)
	repository := dynamo.NewDynamo(client, table) // an empty database: no table at all
	require.NoError(t, repository.Migrate(t.Context()))
	require.NoError(t, repository.Delete(t.Context(), firstSample))

	require.NoError(t, repository.Migrate(t.Context()))

	notes, err := repository.FindAll(t.Context())
	require.NoError(t, err)
	assert.Len(t, notes, 3, "a deleted sample must not come back")
}

func TestMigrateTakesOverATableMadeBefore(t *testing.T) {
	repository := newRepository(t).(*dynamo.Dynamo)
	_, err := repository.Save(t.Context(), &note.Note{ID: firstSample, Title: "своё", Format: note.FormatText})
	require.NoError(t, err)

	require.NoError(t, repository.Migrate(t.Context()))

	notes, err := repository.FindAll(t.Context())
	require.NoError(t, err)
	require.Len(t, notes, 4)
	assert.Equal(t, "своё", notes[0].Title)
}

// Both databases start with the same notes: the list in Go and the SQL migration must not differ.
func TestSamplesAreTheSameAsInPostgres(t *testing.T) {
	pool := testdb.Pool(t) // migrated, then emptied
	_, err := pool.Exec(t.Context(), `DROP TABLE goose_db_version`)
	require.NoError(t, err)
	require.NoError(t, migrations.Up(t.Context(), pool)) // inserts the samples again
	inPostgres, err := postgres.NewPostgres(pool).FindAll(t.Context())
	require.NoError(t, err)
	repository := newRepository(t).(*dynamo.Dynamo)

	require.NoError(t, repository.Migrate(t.Context()))

	inDynamoDB, err := repository.FindAll(t.Context())
	require.NoError(t, err)
	assert.Equal(t, inPostgres, inDynamoDB)
}
