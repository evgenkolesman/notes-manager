package postgres_test

import (
	"notes-manager/internal/note"
	"notes-manager/internal/storage/postgres"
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

// newNote builds a note that is not saved yet.
func newNote(t *testing.T, title, content string, format note.Format) *note.Note {
	t.Helper()
	n, err := note.NewNote(title, content, format)
	require.NoError(t, err)
	return n
}

func save(t *testing.T, repository *postgres.Postgres, notes ...*note.Note) {
	t.Helper()
	for _, n := range notes {
		_, err := repository.Save(t.Context(), n)
		require.NoError(t, err)
	}
}

func TestSavedNoteIsReadBackUnchanged(t *testing.T) {
	repository := postgres.NewPostgres(testdb.Pool(t))
	cases := []*note.Note{
		newNote(t, "список", "молоко\nхлеб 'белый'", note.FormatText),
		newNote(t, "empty", "", note.FormatText),
		newNote(t, "json", `{"a": [1, 2]}`, note.FormatJSON),
	}

	for _, n := range cases {
		save(t, repository, n)

		found, err := repository.Find(t.Context(), n.ID)

		require.NoError(t, err, n.Title)
		assert.Equal(t, n, found)
	}
}

func TestSaveSameNoteTwice(t *testing.T) {
	repository := postgres.NewPostgres(testdb.Pool(t))
	n := newNote(t, "todo", "buy milk", note.FormatText)
	save(t, repository, n)

	_, err := repository.Save(t.Context(), n)

	assert.Error(t, err)
}

func TestFindUnknownNote(t *testing.T) {
	repository := postgres.NewPostgres(testdb.Pool(t))

	_, err := repository.Find(t.Context(), uuid.New())

	assert.ErrorIs(t, err, note.ErrNotFound)
}

func TestFindAllReturnsNotesInOrderOfCreation(t *testing.T) {
	repository := postgres.NewPostgres(testdb.Pool(t))
	first := newNote(t, "first", "1", note.FormatText)
	second := newNote(t, "second", "2", note.FormatText)
	third := newNote(t, "third", "3", note.FormatText)
	save(t, repository, third, first, second)

	notes, err := repository.FindAll(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []note.Note{*first, *second, *third}, notes)
}

func TestFindAllOfEmptyDatabase(t *testing.T) {
	repository := postgres.NewPostgres(testdb.Pool(t))

	notes, err := repository.FindAll(t.Context())

	require.NoError(t, err)
	assert.NotNil(t, notes) // JSON must show [], not null
	assert.Empty(t, notes)
}

func TestDeleteRemovesOnlyThatNote(t *testing.T) {
	repository := postgres.NewPostgres(testdb.Pool(t))
	first := newNote(t, "first", "1", note.FormatText)
	second := newNote(t, "second", "2", note.FormatText)
	save(t, repository, first, second)

	require.NoError(t, repository.Delete(t.Context(), first.ID))

	notes, err := repository.FindAll(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []note.Note{*second}, notes)
}

func TestDeleteUnknownNote(t *testing.T) {
	repository := postgres.NewPostgres(testdb.Pool(t))

	err := repository.Delete(t.Context(), uuid.New())

	assert.ErrorIs(t, err, note.ErrNotFound)
}

func TestLostDatabaseIsAnError(t *testing.T) {
	repository := postgres.NewPostgres(testdb.ClosedPool(t))

	saved, err := repository.Save(t.Context(), newNote(t, "todo", "", note.FormatText))
	assert.Error(t, err)
	assert.Nil(t, saved)

	_, err = repository.Find(t.Context(), uuid.New())
	assert.Error(t, err)
	assert.NotErrorIs(t, err, note.ErrNotFound) // a failure must not look like an absent note

	_, err = repository.FindAll(t.Context())
	assert.Error(t, err)
	assert.Error(t, repository.Delete(t.Context(), uuid.New()))
}
