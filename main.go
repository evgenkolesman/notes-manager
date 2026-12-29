package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"notes-manager/internal/agent"
	"notes-manager/internal/api"
	"notes-manager/internal/config"
	"notes-manager/internal/note"
	"notes-manager/internal/storage/postgres"
	"notes-manager/internal/utils"
	"notes-manager/migrations"

	"github.com/jackc/pgx/v5/pgxpool"
)

// main only puts the parts together: config → pool → migrations → storage → service → agent → handler → server.
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	pool := utils.Must(pgxpool.New(ctx, cfg.DatabaseURL))
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatal("database is not reachable: ", err)
	}
	if err := migrations.Up(ctx, pool); err != nil {
		log.Fatal(err)
	}

	service := note.NewService(postgres.NewPostgres(pool))
	assistant := agent.New(agent.NewOpenAI(cfg.LLMBaseURL, cfg.LLMModel), service)
	handler := api.NewHandler(service, assistant)

	address := net.JoinHostPort(cfg.HTTPHost, cfg.HTTPPort)
	log.Printf("listen to http://%s", address)
	log.Fatal(http.ListenAndServe(address, handler.Routes()))
}
