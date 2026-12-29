package note

import (
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewNote(t *testing.T) {
	cases := []struct {
		name    string
		title   string
		content string
		format  Format
		wantErr error
	}{
		{"text", "todo", "buy milk", FormatText, nil},
		{"empty text is allowed", "todo", "", FormatText, nil},
		{"json object", "todo", `{"a":1}`, FormatJSON, nil},
		{"json array", "todo", `[1,2]`, FormatJSON, nil},
		{"empty title", "", "x", FormatText, ErrEmptyTitle},
		{"blank title", "  \t ", "x", FormatText, ErrEmptyTitle},
		{"unknown format", "todo", "x", "xml", ErrBadFormat},
		{"no format", "todo", "x", "", ErrBadFormat},
		{"broken json", "todo", "{", FormatJSON, ErrBadJSON},
		{"empty json", "todo", "", FormatJSON, ErrBadJSON},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := NewNote(c.title, c.content, c.format)

			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
				assert.Nil(t, got)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.title, got.Title)
			assert.Equal(t, c.content, got.Content)
			assert.Equal(t, c.format, got.Format)
			assert.NotEqual(t, uuid.Nil(), got.ID)
		})
	}
}

func TestNewNoteGivesEachNoteItsOwnID(t *testing.T) {
	first, err := NewNote("todo", "", FormatText)
	require.NoError(t, err)
	second, err := NewNote("todo", "", FormatText)
	require.NoError(t, err)

	assert.NotEqual(t, first.ID, second.ID)
}
