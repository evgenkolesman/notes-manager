package dynamo

import (
	"context"
	"errors"
	"fmt"
	"log"
	"notes-manager/internal/note"
	"strconv"
	"uuid"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// migration is one step of the database, like a file in /migrations for PostgreSQL.
// A new change is a new step with the next version; an applied one is never edited.
type migration struct {
	version int
	name    string
	up      func(d *Dynamo, ctx context.Context) error
}

var steps = []migration{
	{1, "001_create_notes", (*Dynamo).EnsureTable},
	{2, "002_sample_notes", (*Dynamo).addSamples},
}

// Migrate runs the steps this database has not seen yet, as goose does for PostgreSQL.
// The table "<notes table>_migrations" remembers them. There is no lock here: instances that start
// at once may run a step twice, so every step must be safe to repeat.
func (d *Dynamo) Migrate(ctx context.Context) error {
	history := d.table + "_migrations"
	if err := d.ensureTable(ctx, history, "version", types.ScalarAttributeTypeN); err != nil {
		return err
	}
	for _, step := range steps {
		record := map[string]types.AttributeValue{
			"version": &types.AttributeValueMemberN{Value: strconv.Itoa(step.version)},
		}
		found, err := d.client.GetItem(ctx, &dynamodb.GetItemInput{
			TableName: aws.String(history), Key: record, ConsistentRead: aws.Bool(true),
		})
		if err != nil {
			return fmt.Errorf("migration %s: %w", step.name, err)
		}
		if len(found.Item) > 0 {
			continue
		}
		if err := step.up(d, ctx); err != nil {
			return fmt.Errorf("migration %s: %w", step.name, err)
		}
		record["name"] = &types.AttributeValueMemberS{Value: step.name}
		_, err = d.client.PutItem(ctx, &dynamodb.PutItemInput{TableName: aws.String(history), Item: record})
		if err != nil {
			return fmt.Errorf("migration %s: %w", step.name, err)
		}
		log.Println("migration applied:", step.name)
	}
	return nil
}

// samples are the notes that migrations/002_sample_notes.sql puts into PostgreSQL; a test compares the two.
var samples = []note.Note{
	sample("01900000-0000-7000-8000-000000000001", "покупки", "хлеб, молоко, кофе", note.FormatText),
	sample("01900000-0000-7000-8000-000000000002", "идеи для Rust", "прокси перед LLM; очередь задач", note.FormatText),
	sample("01900000-0000-7000-8000-000000000003", "настройки", `{"theme": "dark", "fontSize": 14}`, note.FormatJSON),
	sample("01900000-0000-7000-8000-000000000004", "встреча", "в пятницу в 11:00 показать агента", note.FormatText),
}

func sample(id, title, content string, format note.Format) note.Note {
	return note.Note{ID: uuid.MustParse(id), Title: title, Content: content, Format: format}
}

// addSamples saves the sample notes; a note that is there already stays as it is.
func (d *Dynamo) addSamples(ctx context.Context) error {
	for _, n := range samples {
		_, err := d.Save(ctx, &n)
		if _, exists := errors.AsType[*types.ConditionalCheckFailedException](err); err != nil && !exists {
			return fmt.Errorf("add sample note %s: %w", n.ID, err)
		}
	}
	return nil
}
