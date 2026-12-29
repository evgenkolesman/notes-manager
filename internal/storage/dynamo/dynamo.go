// Package dynamo keeps the notes in DynamoDB.
package dynamo

import (
	"context"
	"errors"
	"fmt"
	"notes-manager/internal/note"
	"slices"
	"time"
	"uuid"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

var _ note.Repository = (*Dynamo)(nil)

type Dynamo struct {
	client *dynamodb.Client
	table  string
}

// itemNote is how a note looks in the table.
type itemNote struct {
	ID      string `dynamodbav:"id"`
	Title   string `dynamodbav:"title"`
	Content string `dynamodbav:"content"`
	Format  string `dynamodbav:"format"`
}

func NewDynamo(client *dynamodb.Client, table string) *Dynamo {
	return &Dynamo{client: client, table: table}
}

// EnsureTable creates the table of the notes if it is not there yet.
func (d *Dynamo) EnsureTable(ctx context.Context) error {
	return d.ensureTable(ctx, d.table, "id", types.ScalarAttributeTypeS)
}

func (d *Dynamo) ensureTable(ctx context.Context, table, key string, keyType types.ScalarAttributeType) error {
	_, err := d.client.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName: aws.String(table),
		// only the key is declared; the other attributes come with the items
		AttributeDefinitions: []types.AttributeDefinition{{AttributeName: aws.String(key), AttributeType: keyType}},
		KeySchema:            []types.KeySchemaElement{{AttributeName: aws.String(key), KeyType: types.KeyTypeHash}},
		BillingMode:          types.BillingModePayPerRequest,
	})
	if _, exists := errors.AsType[*types.ResourceInUseException](err); err != nil && !exists {
		return fmt.Errorf("create table %s: %w", table, err)
	}
	// AWS creates a table in the background; the local one is ready at once
	waiter := dynamodb.NewTableExistsWaiter(d.client)
	return waiter.Wait(ctx, &dynamodb.DescribeTableInput{TableName: aws.String(table)}, time.Minute)
}

func (d *Dynamo) Save(ctx context.Context, n *note.Note) (*note.Note, error) {
	record, err := attributevalue.MarshalMap(d.mapNote(n))
	if err != nil {
		return nil, err
	}

	_, err = d.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(d.table),
		Item:      record,
		// without it PutItem silently replaces the note that has this ID
		ConditionExpression: aws.String("attribute_not_exists(id)"),
	})
	if err != nil {
		return nil, err
	}
	return n, nil
}

func (d *Dynamo) Find(ctx context.Context, id uuid.UUID) (*note.Note, error) {
	out, err := d.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(d.table),
		Key:       key(id),
	})
	if err != nil {
		return nil, err
	}
	if len(out.Item) == 0 {
		return nil, note.ErrNotFound
	}
	var n note.Note
	if err := attributevalue.UnmarshalMapWithOptions(out.Item, &n, readUUID); err != nil {
		return nil, err
	}
	return &n, nil
}

func (d *Dynamo) FindAll(ctx context.Context) ([]note.Note, error) {
	pages := dynamodb.NewScanPaginator(d.client, &dynamodb.ScanInput{TableName: aws.String(d.table)})
	notes := []note.Note{} // not nil: the API must answer [] and not null

	for pages.HasMorePages() { // one page is at most 1 MB
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		var part []note.Note
		if err := attributevalue.UnmarshalListOfMapsWithOptions(page.Items, &part, readUUID); err != nil {
			return nil, err
		}
		notes = append(notes, part...)
	}
	// Scan has no order; a UUIDv7 grows with time, so this is the order of creation
	slices.SortFunc(notes, func(a, b note.Note) int {
		return a.ID.Compare(b.ID)
	})
	return notes, nil
}

func (d *Dynamo) Delete(ctx context.Context, id uuid.UUID) error {
	out, err := d.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName:    aws.String(d.table),
		Key:          key(id),
		ReturnValues: types.ReturnValueAllOld, // to learn whether there was anything to delete
	})
	if err != nil {
		return err
	}
	if len(out.Attributes) == 0 {
		return note.ErrNotFound
	}
	return nil
}

func (d *Dynamo) mapNote(n *note.Note) *itemNote {
	return &itemNote{
		ID:      n.ID.String(),
		Title:   n.Title,
		Content: n.Content,
		Format:  string(n.Format),
	}
}

// readUUID lets uuid.UUID read itself from the string in the table.
func readUUID(o *attributevalue.DecoderOptions) {
	o.UseEncodingUnmarshalers = true
}

func key(id uuid.UUID) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{"id": &types.AttributeValueMemberS{Value: id.String()}}
}
