package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"notes-manager/internal/api"
	"notes-manager/internal/config"
	"notes-manager/internal/note"
	"notes-manager/internal/storage"
	"notes-manager/internal/utils"

	"github.com/jackc/pgx/v5/pgxpool"
)

// main only puts the parts together: config → pool → storage → service → handler → server.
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

	handler := api.NewHandler(note.NewService(storage.NewPostgres(pool)))

	address := net.JoinHostPort(cfg.HTTPHost, cfg.HTTPPort)
	log.Printf("listen to http://%s", address)
	log.Fatal(http.ListenAndServe(address, handler.Routes()))
}
