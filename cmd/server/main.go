package main

import (
	"log"
	"net/http"

	"4row-game/internal/game"
	"4row-game/internal/handlers"
	"4row-game/internal/repository"
	"4row-game/internal/events"
)

func main() {
	log.Println("Starting 4-in-a-Row Game Server...")

	// Configuration
	// In a real app, use os.Getenv
	// For "Local/Offline" support, we default to Memory/Console if connections fail
	
	// 1. Initialize DB
	var repo game.Repository
	postgresConn := "postgres://postgres:postgres@localhost:5432/fourrow?sslmode=disable"
	// Check env if inside docker
	
	pgRepo, err := repository.NewPostgresRepo(postgresConn)
	if err != nil {
		log.Printf("⚠️ Could not connect to Postgres: %v", err)
		log.Println("⚠️ Falling back to In-Memory Repository")
		repo = repository.NewMemoryRepo()
	} else {
		log.Println("✅ Connected to PostgreSQL")
		repo = pgRepo
	}

	// 2. Initialize Kafka
	var producer game.EventProducer
	kafkaProducer := events.NewKafkaProducer([]string{"localhost:9092"}, "game_events")
	// Verify connection? struct doesn't strictly connect on New.
	// But let's assume if we are in memory mode we might want console logs
	// For simplicity, we'll keep Kafka producer unless we know we are offline.
	// But `kafka-go` might hold connection.
	
	// Let's use Console Producer by default if DB failed (assuming "Offline Mode")
	if pgRepo == nil {
		log.Println("⚠️ Using Console Event Logger (No Kafka)")
		producer = events.NewConsoleProducer()
	} else {
		producer = kafkaProducer
	}

	// 3. Manager
	manager := game.NewManager(producer, repo)
	go manager.Run()

	// 4. Handlers
	wsHandler := handlers.NewWSHandler(manager)

	http.HandleFunc("/ws", wsHandler.ServeWS)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	log.Println("Server listening on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
