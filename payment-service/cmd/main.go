package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"strings"

	httpHandler "github.com/Xausdorf/online-store/payment-service/internal/controller/http"
	kafkaConsumer "github.com/Xausdorf/online-store/payment-service/internal/controller/kafka"
	kafkaProducer "github.com/Xausdorf/online-store/payment-service/internal/infrastructure/kafka"
	"github.com/Xausdorf/online-store/payment-service/internal/repository/postgres"
	"github.com/Xausdorf/online-store/payment-service/internal/usecase"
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

	repo := postgres.NewPaymentRepo(db)
	uc := usecase.NewPaymentUseCase(repo)
	h := httpHandler.NewHandler(uc)

	producer := kafkaProducer.NewOutboxProcessor(repo, kafkaBrokers)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go producer.Start(ctx)

	// Listen for order creation to process payment
	consumer := kafkaConsumer.NewConsumer(uc, kafkaBrokers, "orders.created", "payment-service-group")
	go consumer.Start(ctx)

	mux := http.NewServeMux()
	mux.HandleFunc("/account", h.CreateAccount)
	mux.HandleFunc("/balance", h.GetBalance)
	mux.HandleFunc("/deposit", h.Deposit)

	log.Printf("Starting Payment Service on port %s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}

func initSchema(db *sql.DB) {
	query := `
	CREATE TABLE IF NOT EXISTS accounts (
		user_id INT PRIMARY KEY,
		balance BIGINT NOT NULL,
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
