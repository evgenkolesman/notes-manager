// The tests are outside the package: storage imports note, so note cannot import storage back.
package note_test

import (
	"context"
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

// newService returns a service over a real database without notes.
func newService(t *testing.T) *note.Service {
	t.Helper()
	return note.NewService(postgres.NewPostgres(testdb.Pool(t)))
}

// newBrokenService returns a service whose database is gone.
func newBrokenService(t *testing.T) *note.Service {
	t.Helper()
	return note.NewService(postgres.NewPostgres(testdb.ClosedPool(t)))
}

// createNote saves a note through the service and stops the test if that fails.
func createNote(t *testing.T, service *note.Service, title string) *note.Note {
	t.Helper()
	created, err := service.Create(t.Context(), note.Note{Title: title, Content: "buy milk", Format: note.FormatText})
	require.NoError(t, err)
	return created
}

func TestCreateSavesNote(t *testing.T) {
	service := newService(t)

	created := createNote(t, service, "todo")

	found, err := service.Find(t.Context(), created.ID)
	require.NoError(t, err)
	assert.Equal(t, created, found)
}

func TestCreateIgnoresGivenID(t *testing.T) {
	service := newService(t)
	given := uuid.New()

	created, err := service.Create(t.Context(), note.Note{ID: given, Title: "todo", Format: note.FormatText})

	require.NoError(t, err)
	assert.NotEqual(t, given, created.ID)
}

func TestCreateRejectsBrokenJSON(t *testing.T) {
	service := newService(t)

	_, err := service.Create(t.Context(), note.Note{Title: "todo", Content: "{", Format: note.FormatJSON})

	assert.ErrorIs(t, err, note.ErrBadJSON)
	notes, err := service.FindAll(t.Context())
	require.NoError(t, err)
	assert.Empty(t, notes)
}

func TestCreateReturnsRepositoryError(t *testing.T) {
	service := newBrokenService(t)

	created, err := service.Create(t.Context(), note.Note{Title: "todo", Format: note.FormatText})

	assert.Error(t, err)
	assert.Nil(t, created)
}

func TestFindReturnsThatNote(t *testing.T) {
	service := newService(t)
	createNote(t, service, "first")
	second := createNote(t, service, "second")

	found, err := service.Find(t.Context(), second.ID)

	require.NoError(t, err)
	assert.Equal(t, second, found)
}

func TestFindUnknownNote(t *testing.T) {
	service := newService(t)

	_, err := service.Find(t.Context(), uuid.New())

	assert.ErrorIs(t, err, note.ErrNotFound)
}

func TestFindAllHidesContent(t *testing.T) {
	service := newService(t)
	first := createNote(t, service, "first")
	createNote(t, service, "second")

	notes, err := service.FindAll(t.Context())

	require.NoError(t, err)
	require.Len(t, notes, 2)
	for _, listed := range notes {
		assert.Empty(t, listed.Content)
	}
	stored, err := service.Find(t.Context(), first.ID)
	require.NoError(t, err)
	assert.Equal(t, "buy milk", stored.Content) // hidden in the list only
}

func TestFindAllReturnsRepositoryError(t *testing.T) {
	service := newBrokenService(t)

	_, err := service.FindAll(t.Context())

	assert.Error(t, err)
}

func TestDeleteRemovesOnlyThatNote(t *testing.T) {
	service := newService(t)
	first := createNote(t, service, "first")
	second := createNote(t, service, "second")

	require.NoError(t, service.Delete(t.Context(), first.ID))

	_, err := service.Find(t.Context(), first.ID)
	assert.ErrorIs(t, err, note.ErrNotFound)
	_, err = service.Find(t.Context(), second.ID)
	assert.NoError(t, err)
}

func TestDeleteUnknownNote(t *testing.T) {
	service := newService(t)

	err := service.Delete(t.Context(), uuid.New())

	assert.ErrorIs(t, err, note.ErrNotFound)
}

func TestServicePassesContextToRepository(t *testing.T) {
	service := newService(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := service.Create(ctx, note.Note{Title: "todo", Format: note.FormatText})
	assert.ErrorIs(t, err, context.Canceled)
	_, err = service.Find(ctx, uuid.New())
	assert.ErrorIs(t, err, context.Canceled)
	_, err = service.FindAll(ctx)
	assert.ErrorIs(t, err, context.Canceled)
	assert.ErrorIs(t, service.Delete(ctx, uuid.New()), context.Canceled)
}
