package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/sourcerook/rook-note-api/internal/config"
	"github.com/sourcerook/rook-note-api/internal/database"
)

func main() {

	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatalf("load .env: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load configuration: %v", err)
	}

	dbCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	db, err := database.Open(dbCtx, cfg.DatabaseURL)
	cancel()

	if err != nil {
		log.Fatalf("connect database: %v", err)
	}

	log.Println("PostgreSQL connected")

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	fmt.Printf("Starting Rook Note API on %s", server.Addr)

	err = serve(server)

	db.Close()

	if err != nil {
		log.Fatalf("server: %v", err)
	}
}
