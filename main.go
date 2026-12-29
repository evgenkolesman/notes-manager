package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", ping)

	log.Println("слушаю http://localhost:8090")
	log.Fatal(http.ListenAndServe(":8090", mux))
}

func ping(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "pong")
}
