package postgres_test

import (
	"notes-manager/internal/note"
	"notes-manager/internal/storage/postgres"
	"notes-manager/internal/storage/storagetest"
	"notes-manager/internal/testdb"
	"testing"
)

// The same checks as for DynamoDB: the two repositories must behave alike.
func TestContract(t *testing.T) {
	storagetest.Run(t, func(t *testing.T) note.Repository {
		return postgres.NewPostgres(testdb.Pool(t))
	})
}
