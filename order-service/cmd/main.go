package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"strings"

	httpHandler "github.com/Xausdorf/online-store/order-service/internal/controller/http"
	kafkaConsumer "github.com/Xausdorf/online-store/order-service/internal/controller/kafka"
	kafkaProducer "github.com/Xausdorf/online-store/order-service/internal/infrastructure/kafka"
	"github.com/Xausdorf/online-store/order-service/internal/repository/postgres"
	"github.com/Xausdorf/online-store/order-service/internal/usecase"
	_ "github.com/lib/pq"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	kafkaBrokers := strings.Split(os.Getenv("KAFKA_BROKERS"), ",")
	if len(kafkaBrokers) == 0 {
		kafkaBrokers = []string{"localhost:9092"}
	}
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Failed to open DB: %v", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping DB: %v", err)
	}
	initSchema(db)

	repo := postgres.NewOrderRepo(db)

	uc := usecase.NewOrderUseCase(repo)

	h := httpHandler.NewHandler(uc)

	producer := kafkaProducer.NewOutboxProcessor(repo, kafkaBrokers)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go producer.Start(ctx)

	consumer := kafkaConsumer.NewConsumer(repo, kafkaBrokers, "payments.processed", "order-service-group")
	go consumer.Start(ctx)

	mux := http.NewServeMux()
	mux.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			h.CreateOrder(w, r)
		case http.MethodGet:
			h.GetOrders(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	log.Printf("Starting Order Service on port %s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}

// Simplified migration
func initSchema(db *sql.DB) {
	query := `
	CREATE TABLE IF NOT EXISTS orders (
		id SERIAL PRIMARY KEY,
		user_id INT NOT NULL,
		item TEXT,
		amount BIGINT NOT NULL,
		status TEXT NOT NULL,
		created_at TIMESTAMP NOT NULL,
		updated_at TIMESTAMP NOT NULL
	);
	CREATE TABLE IF NOT EXISTS outbox (
		id SERIAL PRIMARY KEY,
		payload JSONB NOT NULL,
		topic TEXT NOT NULL,
		status TEXT NOT NULL,
		created_at TIMESTAMP NOT NULL
	);
	`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatalf("Failed to init schema: %v", err)
	}
}
