# Libraries / Библиотеки

Versions are in `go.mod`. Add a library with `go get <path>`, drop the unused ones with `go mod tidy`.

Версии записаны в `go.mod`. Добавить библиотеку: `go get <путь>`, убрать лишние: `go mod tidy`.

## Application / Приложение

| Library | What it does | Что делает | Where / Где |
|---|---|---|---|
| `github.com/jackc/pgx/v5` | PostgreSQL driver and connection pool | драйвер PostgreSQL и пул соединений | `internal/storage/postgres`, `main.go` |
| `github.com/pressly/goose/v3` | database migrations, like Liquibase | миграции схемы, как Liquibase | `migrations` |
| `github.com/joho/godotenv` | loads `.env` into environment variables | читает `.env` в переменные окружения | `internal/config` |

## DynamoDB (`STORAGE=dynamodb`)

| Library | What it does | Что делает | Where / Где |
|---|---|---|---|
| `github.com/aws/aws-sdk-go-v2/service/dynamodb` | DynamoDB client | клиент DynamoDB | `internal/storage/dynamo` |
| `github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue` | converts Go structs to DynamoDB items and back | переводит структуры Go в записи DynamoDB и обратно | `internal/storage/dynamo` |
| `github.com/aws/aws-sdk-go-v2/config` | reads AWS region and keys from the environment | берёт регион и ключи AWS из окружения | `main.go` |
| `github.com/aws/aws-sdk-go-v2` | base package of the SDK (`aws.String`) | основной пакет SDK | `internal/storage/dynamo` |
| `github.com/aws/aws-sdk-go-v2/credentials` | fixed keys for the local database in tests | постоянные ключи для локальной базы в тестах | `internal/testdb` |

## Tests / Тесты

| Library | What it does | Что делает | Where / Где |
|---|---|---|---|
| `github.com/stretchr/testify` | short checks: `assert` and `require` | короткие проверки, как AssertJ | `*_test.go` |
| `github.com/testcontainers/testcontainers-go` | starts Docker containers from tests | поднимает Docker-контейнеры из тестов | `internal/testdb` |
| `github.com/testcontainers/testcontainers-go/modules/postgres` | ready-made PostgreSQL container | готовый контейнер PostgreSQL | `internal/testdb` |

## Standard library, nothing to install / Стандартная библиотека, ставить не нужно

| Package | What it does | Что делает |
|---|---|---|
| `net/http` | HTTP server and client; the agent calls the model with it, without an LLM library | HTTP-сервер и клиент; агент ходит им к модели без LLM-библиотеки |
| `encoding/json` | JSON | JSON |
| `uuid` | identifiers (new in Go 1.27) | идентификаторы (появился в Go 1.27) |
| `embed` | puts files into the binary | вшивает файлы в бинарник |
| `context` | cancellation and timeouts | отмена и таймауты |
| `testing`, `net/http/httptest` | tests and a fake HTTP server | тесты и подставной HTTP-сервер |

## Docker images / Образы

| Image | Purpose | Зачем |
|---|---|---|
| `postgres:14.9` | database, also in tests | база данных, и в тестах тоже |
| `amazon/dynamodb-local` | DynamoDB on your own machine | DynamoDB на своей машине |
| `golang:1.27` | builds the application | сборка приложения |
| `gcr.io/distroless/static-debian12:nonroot` | runs the binary: no shell, not root | запуск бинарника: без shell и не от root |
