package main

import (
	"context"
	"flag"
	"log"

	"example.com/internal/config"
	"example.com/internal/database"
)

func main() {
	email := flag.String("email", "", "email of the account to promote to admin")
	flag.Parse()

	if *email == "" {
		log.Fatal("usage: go run ./cmd/promote -email=cissokho@gmail.com")
	}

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

	command, err := pool.Exec(ctx,
		`UPDATE users SET role = 'admin' WHERE lower(email) = lower($1)`, *email)
	if err != nil {
		log.Fatal(err)
	}
	if command.RowsAffected() == 0 {
		log.Fatalf("no user found with email %s", *email)
	}
	log.Printf("%s is now admin", *email)
}
