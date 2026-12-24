package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"example.com/internal/config"
	"example.com/internal/database"
	"example.com/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	srv := server.New(pool, cfg.JWTSecret)

	httpServer := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      srv.Handler(),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Todo API listening on http://localhost:%s", cfg.Port)
	log.Fatal(httpServer.ListenAndServe())
}
