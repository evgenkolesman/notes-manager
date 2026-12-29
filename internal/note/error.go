package note

import "errors"

var (
	ErrNotFound   = errors.New("note not found")
	ErrEmptyTitle = errors.New("empty title")
	ErrBadFormat  = errors.New("unknown format")
	ErrBadJSON    = errors.New("content is not valid json")
)
