package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"notes-manager/internal/agent"
	"notes-manager/internal/api"
	"notes-manager/internal/config"
	"notes-manager/internal/note"
	"notes-manager/internal/storage/dynamo"
	"notes-manager/internal/storage/postgres"
	"notes-manager/internal/utils"
	"notes-manager/migrations"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/jackc/pgx/v5/pgxpool"
)

// main only puts the parts together: config → storage → service → agent → handler → server.
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	repository, closeStorage, err := openStorage(context.Background(), cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer closeStorage()

	service := note.NewService(repository)
	assistant := agent.New(agent.NewOpenAI(cfg.LLMBaseURL, cfg.LLMModel), service)
	handler := api.NewHandler(service, assistant)

	address := net.JoinHostPort(cfg.HTTPHost, cfg.HTTPPort)
	log.Printf("listen to http://%s, storage: %s", address, cfg.Storage)
	log.Fatal(http.ListenAndServe(address, handler.Routes()))
}

// openStorage connects to the database that STORAGE names and prepares its schema.
// The function it returns closes the connection.
func openStorage(ctx context.Context, cfg config.Config) (note.Repository, func(), error) {
	if cfg.Storage == config.DynamoDB {
		repository, err := openDynamoDB(ctx, cfg)
		return repository, func() {}, err
	}

	pool := utils.MustMapWithErrorThrown(pgxpool.New(ctx, cfg.DatabaseURL))
	if err := pool.Ping(ctx); err != nil {
		return nil, nil, fmt.Errorf("database is not reachable: %w", err)
	}
	if err := migrations.Up(ctx, pool); err != nil {
		return nil, nil, err
	}
	return postgres.NewPostgres(pool), pool.Close, nil
}

// openDynamoDB takes the region and the keys from the environment, as every AWS client does.
func openDynamoDB(ctx context.Context, cfg config.Config) (*dynamo.Dynamo, error) {
	settings, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("aws settings: %w", err)
	}
	client := dynamodb.NewFromConfig(settings, func(o *dynamodb.Options) {
		o.BaseEndpoint = aws.String(cfg.DynamoDBEndpoint)
	})
	repository := dynamo.NewDynamo(client, cfg.DynamoDBTable)
	if err := repository.EnsureTable(ctx); err != nil {
		return nil, err
	}
	return repository, repository.AddSamples(ctx) // PostgreSQL gets the same ones from a migration
}
