package testdb

import (
	"context"
	"sync"
	"testing"
	"uuid"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

var (
	dynamoContainer *testcontainers.DockerContainer
	startDynamo     = sync.OnceValues(startDynamoDB)
)

// DynamoDB returns a client of a DynamoDB in a container and a table name that no other test uses.
func DynamoDB(t *testing.T) (*dynamodb.Client, string) {
	t.Helper()
	endpoint, err := startDynamo()
	require.NoError(t, err, "start DynamoDB")
	return dynamoClient(endpoint, 3), "notes-" + uuid.New().String()
}

// LostDynamoDB returns a client that fails every call, as a lost database would.
func LostDynamoDB() *dynamodb.Client {
	return dynamoClient("http://127.0.0.1:1", 1)
}

func dynamoClient(endpoint string, attempts int) *dynamodb.Client {
	return dynamodb.New(dynamodb.Options{
		Region:           "eu-central-1",
		BaseEndpoint:     aws.String(endpoint),
		Credentials:      credentials.NewStaticCredentialsProvider("local", "local", ""),
		RetryMaxAttempts: attempts,
	})
}

func startDynamoDB() (string, error) {
	useDockerSocket()
	ctx := context.Background()
	var err error
	dynamoContainer, err = testcontainers.Run(ctx, "amazon/dynamodb-local",
		testcontainers.WithCmd("-jar", "DynamoDBLocal.jar", "-sharedDb", "-inMemory"),
		testcontainers.WithExposedPorts("8000/tcp"),
		testcontainers.WithWaitStrategy(wait.ForListeningPort("8000/tcp")),
	)
	if err != nil {
		return "", err
	}
	return dynamoContainer.PortEndpoint(ctx, "8000/tcp", "http")
}
