package note

import (
	"context"
	"uuid"
)

type Repository interface {
	Save(ctx context.Context, note *Note) (*Note, error)
	Find(ctx context.Context, uuid uuid.UUID) (*Note, error)
	FindAll(ctx context.Context) ([]Note, error)
	Delete(ctx context.Context, uuid uuid.UUID) error
}
