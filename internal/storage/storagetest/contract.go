// Package storagetest holds what every implementation of note.Repository must do.
// The tests of each database run it, so the two cannot drift apart unnoticed.
package storagetest

import (
	"notes-manager/internal/note"
	"strconv"
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Run checks the contract. newRepository returns an empty repository each time it is called.
func Run(t *testing.T, newRepository func(t *testing.T) note.Repository) {
	t.Run("a saved note is read back unchanged", func(t *testing.T) {
		repository := newRepository(t)
		saved := newNote(t, "заголовок", `{"a": 1}`, note.FormatJSON)
		save(t, repository, saved)

		found, err := repository.Find(t.Context(), saved.ID)

		require.NoError(t, err)
		assert.Equal(t, saved, found)
	})

	t.Run("the same note cannot be saved twice", func(t *testing.T) {
		repository := newRepository(t)
		saved := newNote(t, "первая", "текст", note.FormatText)
		save(t, repository, saved)

		changed := *saved
		changed.Title = "вторая"
		_, err := repository.Save(t.Context(), &changed)

		require.Error(t, err)
		found, err := repository.Find(t.Context(), saved.ID)
		require.NoError(t, err)
		assert.Equal(t, "первая", found.Title)
	})

	t.Run("an unknown note is not found", func(t *testing.T) {
		_, err := newRepository(t).Find(t.Context(), uuid.NewV7())

		assert.ErrorIs(t, err, note.ErrNotFound)
	})

	t.Run("no notes is an empty list, not nil", func(t *testing.T) {
		notes, err := newRepository(t).FindAll(t.Context())

		require.NoError(t, err)
		assert.Equal(t, []note.Note{}, notes)
	})

	t.Run("all notes come in the order of creation", func(t *testing.T) {
		repository := newRepository(t)
		var created []note.Note
		for i := range 10 {
			created = append(created, *newNote(t, strconv.Itoa(i), "текст", note.FormatText))
		}
		for i := len(created) - 1; i >= 0; i-- { // saved backwards on purpose
			save(t, repository, &created[i])
		}

		notes, err := repository.FindAll(t.Context())

		require.NoError(t, err)
		assert.Equal(t, created, notes)
	})

	t.Run("more than one megabyte comes back whole", func(t *testing.T) {
		repository := newRepository(t)
		big := strings.Repeat("x", 350_000)
		for range 4 {
			save(t, repository, newNote(t, "большая", big, note.FormatText))
		}

		notes, err := repository.FindAll(t.Context())

		require.NoError(t, err)
		assert.Len(t, notes, 4)
	})

	t.Run("delete removes only that note", func(t *testing.T) {
		repository := newRepository(t)
		removed := newNote(t, "убрать", "", note.FormatText)
		kept := newNote(t, "оставить", "", note.FormatText)
		save(t, repository, removed, kept)

		require.NoError(t, repository.Delete(t.Context(), removed.ID))

		notes, err := repository.FindAll(t.Context())
		require.NoError(t, err)
		assert.Equal(t, []note.Note{*kept}, notes)
	})

	t.Run("delete of an unknown note is not found", func(t *testing.T) {
		err := newRepository(t).Delete(t.Context(), uuid.NewV7())

		assert.ErrorIs(t, err, note.ErrNotFound)
	})
}

func newNote(t *testing.T, title, content string, format note.Format) *note.Note {
	t.Helper()
	n, err := note.NewNote(title, content, format)
	require.NoError(t, err)
	return n
}

func save(t *testing.T, repository note.Repository, notes ...*note.Note) {
	t.Helper()
	for _, n := range notes {
		_, err := repository.Save(t.Context(), n)
		require.NoError(t, err)
	}
}
