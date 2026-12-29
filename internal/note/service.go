package note

import "uuid"

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (service *Service) Create(note Note) (*Note, error) {
	newNote, err := FromNoteToNewNote(note)
	if err != nil {
		return nil, err
	}

	var savedNote, errSave = service.repository.Save(newNote)
	if errSave != nil {
		return nil, errSave
	}
	return savedNote, nil
}

func (service *Service) Find(uuid uuid.UUID) (*Note, error) {
	return service.repository.Find(uuid)
}

func (service *Service) FindAll() ([]Note, error) {
	notes, err := service.repository.FindAll()
	if err != nil {
		return nil, err
	}
	for i := range notes {
		notes[i].Content = ""
	}
	return notes, nil
}

func (service *Service) Delete(uuid uuid.UUID) error {
	return service.repository.Delete(uuid)
}
