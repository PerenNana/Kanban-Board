package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	_ "Uebungsprojekt/backend/docs"
	"Uebungsprojekt/backend/internal"
)

// --- main: Connect server to database and start server ---
// @title				Kanban API
// @version				2.0
// @description			REST-API für das Kanban-Board (Boards, Spalten, Karten).
// @BasePath			/api/v2
func main() {
	connString := os.Getenv("DATABASE_URL")
	if connString == "" {
		log.Fatal("DATABASE_URL env var not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := internal.NewDB(ctx, connString)
	if err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}
	defer db.Close()

	secret := os.Getenv("AUTH_SECRET")
	if secret == "" {
		log.Fatal("AUTH_SECRET env var not set")
	}

	handler := internal.PrepareServer(":80", db, []byte(secret))

	log.Println("🚀 listening on :80")
	log.Fatal(http.ListenAndServe(":80", handler))
}
