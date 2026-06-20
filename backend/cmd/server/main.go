package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/reptation/urban-foraging-map/backend/internal/db"
	"github.com/reptation/urban-foraging-map/backend/internal/handlers"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load("backend/.env", ".env")

	ctx := context.Background()
	pool, err := db.Connect(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	addr := os.Getenv("API_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	server := handlers.New(pool)

	log.Printf("API listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, server.Routes()))
}
