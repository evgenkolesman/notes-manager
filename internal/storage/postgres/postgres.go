package postgres

import (
	"context"
	"errors"
	"notes-manager/internal/note"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ note.Repository = (*Postgres)(nil)

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}

func (p *Postgres) Save(ctx context.Context, n *note.Note) (*note.Note, error) {
	_, err := p.pool.Exec(ctx,
		`INSERT INTO notes (id, title, content, format) VALUES ($1, $2, $3, $4)`,
		n.ID, n.Title, n.Content, n.Format)
	if err != nil {
		return nil, err
	}
	return n, nil
}

func (p *Postgres) Find(ctx context.Context, id uuid.UUID) (*note.Note, error) {
	var n note.Note
	err := p.pool.QueryRow(ctx,
		`SELECT id, title, content, format FROM notes WHERE id = $1`, id).
		Scan(&n.ID, &n.Title, &n.Content, &n.Format)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, note.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (p *Postgres) FindAll(ctx context.Context) ([]note.Note, error) {
	rows, err := p.pool.Query(ctx,
		`SELECT id, title, content, format FROM notes ORDER BY id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[note.Note])
}

func (p *Postgres) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := p.pool.Exec(ctx, `DELETE FROM notes WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return note.ErrNotFound
	}
	return nil
}
