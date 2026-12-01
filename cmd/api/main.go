package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/sourcerook/rook-note-api/internal/config"
)

func main() {

	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatalf("load .env: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load configuration: %v", err)
	}

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	fmt.Printf("Starting Rook Note API on %s", server.Addr)

	if err := serve(server); err != nil {
		log.Fatalf("server: %v", err)
	}
}
