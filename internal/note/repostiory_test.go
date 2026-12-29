package note

import (
	"context"
	"slices"
	"uuid"
)

var _ Repository = (*FakeRepository)(nil)

// FakeRepository keeps notes in a slice and follows the same contract as a real storage.
type FakeRepository struct {
	saved []Note
	err   error // when set, every method fails with it
}

func (f *FakeRepository) Save(ctx context.Context, note *Note) (*Note, error) {
	if err := f.failure(ctx); err != nil {
		return nil, err
	}
	newNote := *note
	f.saved = append(f.saved, newNote)
	return note, nil
}

func (f *FakeRepository) Find(ctx context.Context, id uuid.UUID) (*Note, error) {
	if err := f.failure(ctx); err != nil {
		return nil, err
	}
	i := f.indexOf(id)
	if i < 0 {
		return nil, ErrNotFound
	}
	found := f.saved[i]
	return &found, nil
}

func (f *FakeRepository) FindAll(ctx context.Context) ([]Note, error) {
	if err := f.failure(ctx); err != nil {
		return nil, err
	}
	// a copy: whoever gets the list must not be able to change what is stored
	return slices.Clone(f.saved), nil
}

func (f *FakeRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := f.failure(ctx); err != nil {
		return err
	}
	i := f.indexOf(id)
	if i < 0 {
		return ErrNotFound
	}
	f.saved = slices.Delete(f.saved, i, i+1)
	return nil
}

// failure is what a real storage would fail with: a cancelled request or a broken connection.
func (f *FakeRepository) failure(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return f.err
}

func (f *FakeRepository) indexOf(id uuid.UUID) int {
	for i, stored := range f.saved {
		if stored.ID == id {
			return i
		}
	}
	return -1
}
