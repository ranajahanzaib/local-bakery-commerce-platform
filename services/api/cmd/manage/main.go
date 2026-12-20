package main

import (
	"context"
	"log"
	"os"
	"porchloaf/api/internal/platform"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: manage migrate|seed|create-admin")
	}
	ctx := context.Background()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL is required")
	}
	db, e := pgxpool.New(ctx, url)
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	switch os.Args[1] {
	case "migrate":
		e = platform.Init(ctx, db, false)
	case "seed":
		if os.Getenv("DEMO_MODE") != "true" {
			log.Fatal("seed requires DEMO_MODE=true")
		}
		e = platform.Init(ctx, db, true)
	case "create-admin":
		email := strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_EMAIL")))
		password := os.Getenv("ADMIN_PASSWORD")
		if !strings.Contains(email, "@") || len(password) < 12 || len(password) > 72 {
			log.Fatal("ADMIN_EMAIL and ADMIN_PASSWORD (12–72 bytes) are required")
		}
		if e = platform.Init(ctx, db, false); e != nil {
			break
		}
		pw, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			log.Fatal(err)
		}
		// An existing account is never promoted by this command.
		_, e = db.Exec(ctx, "INSERT INTO users(id,email,password,role) VALUES(md5(random()::text||clock_timestamp()::text),$1,$2,'admin')", email, string(pw))
	default:
		log.Fatal("unknown command")
	}
	if e != nil {
		log.Fatal(e)
	}
	log.Print("Command completed")
}
