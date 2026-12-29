package note

import (
	"context"
	"uuid"
)

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (service *Service) Create(ctx context.Context, note Note) (*Note, error) {
	newNote, err := FromNoteToNewNote(note)
	if err != nil {
		return nil, err
	}

	var savedNote, errSave = service.repository.Save(ctx, newNote)
	if errSave != nil {
		return nil, errSave
	}
	return savedNote, nil
}

func (service *Service) Find(ctx context.Context, id uuid.UUID) (*Note, error) {
	return service.repository.Find(ctx, id)
}

func (service *Service) FindAll(ctx context.Context) ([]Note, error) {
	notes, err := service.repository.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	for i := range notes {
		notes[i].Content = ""
	}
	return notes, nil
}

func (service *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return service.repository.Delete(ctx, id)
}
