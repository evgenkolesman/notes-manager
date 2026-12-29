// Package migrations holds the schema of the database and brings a database up to it.
// The SQL files are built into the binary, so the application needs nothing beside itself.
//
// A new change of the schema is a new file with the next number: an applied one is never edited.
package migrations

import (
	"context"
	"embed"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

//go:embed *.sql
var files embed.FS

// Up applies the migrations the database does not have yet. goose remembers the applied ones
// in the table goose_db_version, and the lock lets only one instance of the application do this at a time.
func Up(ctx context.Context, pool *pgxpool.Pool) error {
	db := stdlib.OpenDBFromPool(pool) // goose works through database/sql
	defer db.Close()                  // the pool stays open

	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return fmt.Errorf("migrations: %w", err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, db, files, goose.WithSessionLocker(locker))
	if err != nil {
		return fmt.Errorf("migrations: %w", err)
	}
	applied, err := provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("migrations: %w", err)
	}
	for _, result := range applied {
		log.Println("migration applied:", result.Source.Path)
	}
	return nil
}
