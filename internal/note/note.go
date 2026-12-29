package note

import (
	"encoding/json"
	"strings"
	"uuid"
)

// Note это одна запись: заголовок и большой текст
type Note struct {
	ID      uuid.UUID `json:"id"`
	Title   string    `json:"title"`
	Content string    `json:"text"`
	Format  Format    `json:"format"`
}

func FromNoteToNewNote(note Note) (*Note, error) {
	return NewNote(note.Title, note.Content, note.Format)
}

func NewNote(title, content string, format Format) (*Note, error) {

	if strings.TrimSpace(title) == "" {
		return nil, ErrEmptyTitle
	}

	switch format {
	case FormatText:
	case FormatJSON:
		if !json.Valid([]byte(content)) {
			return nil, ErrBadJSON
		}
	default:
		return nil, ErrBadFormat
	}

	return &Note{
		ID:      uuid.NewV7(),
		Title:   title,
		Content: content,
		Format:  format,
	}, nil
}

func (n *Note) Rename(title string) {
	n.Title = title
}

type Format string

const (
	FormatText Format = "text"
	FormatJSON Format = "json"
)
