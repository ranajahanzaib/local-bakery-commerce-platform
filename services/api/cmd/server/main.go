package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"porchloaf/api/internal/platform"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	if os.Getenv("DATABASE_URL") == "" {
		log.Fatal("DATABASE_URL is required")
	}
	db, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err = platform.Init(ctx, db, os.Getenv("DEMO_MODE") == "true"); err != nil {
		log.Fatal(err)
	}
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			if e := platform.ProcessWaitlist(ctx, db); e != nil {
				log.Print("waitlist processing failed")
			}
		}
	}()
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			if e := platform.DeliverNotifications(ctx, db); e != nil {
				log.Print("notification processing failed")
			}
		}
	}()
	go func() {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			if e := platform.ProcessRefunds(ctx, db); e != nil {
				log.Print("refund processing failed")
			}
		}
	}()
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	server := &http.Server{Addr: ":" + port, Handler: platform.Handler(db, os.Getenv("DEMO_MODE") == "true"), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(server.ListenAndServe())
}
