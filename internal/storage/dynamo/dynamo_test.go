// Integration tests: a real DynamoDB Local in a container.
package dynamo_test

import (
	"notes-manager/internal/note"
	"notes-manager/internal/storage/dynamo"
	"notes-manager/internal/storage/storagetest"
	"notes-manager/internal/testdb"
	"os"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	os.Exit(testdb.Run(m))
}

// newRepository gives every test a table of its own.
func newRepository(t *testing.T) note.Repository {
	t.Helper()
	client, table := testdb.DynamoDB(t)
	repository := dynamo.NewDynamo(client, table)
	require.NoError(t, repository.EnsureTable(t.Context()))
	return repository
}

func TestContract(t *testing.T) {
	storagetest.Run(t, newRepository)
}

// The application calls it at every start.
func TestEnsureTableKeepsTheNotes(t *testing.T) {
	client, table := testdb.DynamoDB(t)
	repository := dynamo.NewDynamo(client, table)
	require.NoError(t, repository.EnsureTable(t.Context()))
	saved, err := note.NewNote("переживёт", "", note.FormatText)
	require.NoError(t, err)
	_, err = repository.Save(t.Context(), saved)
	require.NoError(t, err)

	require.NoError(t, repository.EnsureTable(t.Context()))

	_, err = repository.Find(t.Context(), saved.ID)
	assert.NoError(t, err)
}

func TestLostDatabaseIsAnError(t *testing.T) {
	repository := dynamo.NewDynamo(testdb.LostDynamoDB(), "notes")

	_, err := repository.FindAll(t.Context())
	assert.Error(t, err)
	_, err = repository.Find(t.Context(), uuid.NewV7())
	assert.Error(t, err)
	assert.NotErrorIs(t, err, note.ErrNotFound)
	_, err = repository.Save(t.Context(), &note.Note{ID: uuid.NewV7()})
	assert.Error(t, err)
	assert.Error(t, repository.Delete(t.Context(), uuid.NewV7()))
}
