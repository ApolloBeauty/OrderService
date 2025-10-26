package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"order-service/internal/cache"
	"order-service/internal/database"
	"order-service/internal/handler"
	"order-service/internal/models"

	"github.com/nats-io/stan.go"
)

func main() {
	log.Println("Starting Order Service...")

	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "orders_user")
	dbPassword := getEnv("DB_PASSWORD", "your_secure_password")
	dbName := getEnv("DB_NAME", "orders_db")

	natsHost := getEnv("NATS_HOST", "localhost")
	natsPort := getEnv("NATS_PORT", "4222")

	db, err := database.NewPostgresDB(dbHost, dbPort, dbUser, dbPassword, dbName)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Println("Connected to PostgreSQL")

	orderCache := cache.NewCache()
	log.Println("Cache initialized")

	log.Println("Restoring cache from database...")
	orders, err := db.GetAllOrders()
	if err != nil {
		log.Printf("Warning: Failed to restore cache: %v", err)
	} else {
		orderCache.LoadFromSlice(orders)
		log.Printf("Cache restored: %d orders loaded", orderCache.Count())
	}

	sc, err := stan.Connect("test-cluster", "order-service-1", stan.NatsURL("nats://"+natsHost+":"+natsPort))
	if err != nil {
		log.Fatalf("Failed to connect to NATS Streaming: %v", err)
	}
	defer sc.Close()
	log.Println("Connected to NATS Streaming")

	_, err = sc.Subscribe("orders", func(msg *stan.Msg) {
		log.Printf("Received message: %s", string(msg.Data))

		var order models.Order
		if err := json.Unmarshal(msg.Data, &order); err != nil {
			log.Printf("Error unmarshaling order: %v", err)
			return
		}

		if err := order.Validate(); err != nil {
			log.Printf("Invalid order data: %v", err)
			return
		}

		if err := db.SaveOrder(&order); err != nil {
			log.Printf("Error saving order to database: %v", err)
			return
		}

		orderCache.Set(order.OrderUID, &order)
		log.Printf("Order %s processed successfully", order.OrderUID)
		msg.Ack()
	}, stan.DurableName("order-service-durable"))

	if err != nil {
		log.Fatalf("Failed to subscribe: %v", err)
	}
	log.Println("Subscribed to 'orders' channel")

	h := handler.NewHandler(orderCache, db)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      h,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Println("Static files served from /static/")
	log.Println("API endpoints: /api/orders and /api/orders/{id}")
	log.Println("Web interface: http://localhost:8080")

	go func() {
		log.Println("HTTP server started on :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
