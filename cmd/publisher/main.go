package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	stan "github.com/nats-io/stan.go"
)

func main() {
	natsHost := getEnv("NATS_HOST", "localhost")
	natsPort := getEnv("NATS_PORT", "4222")
	natsURL := fmt.Sprintf("nats://%s:%s", natsHost, natsPort)

	var sc stan.Conn
	var err error
	maxRetries := 10

	for i := 0; i < maxRetries; i++ {
		sc, err = stan.Connect("test-cluster", "order-publisher-1", stan.NatsURL(natsURL))
		if err == nil {
			log.Println("✓ Connected to NATS Streaming")
			break
		}
		log.Printf("Waiting for NATS Streaming... attempt %d/%d", i+1, maxRetries)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatalf("Failed to connect to NATS Streaming after %d attempts: %v", maxRetries, err)
	}
	defer sc.Close()

	order := map[string]interface{}{
		"order_uid":    fmt.Sprintf("test_order_%d", time.Now().Unix()),
		"track_number": "WBILMTESTTRACK",
		"entry":        "WBIL",
		"delivery": map[string]interface{}{
			"name":    "Ivan Ivanov",
			"phone":   "+79001234567",
			"zip":     "123456",
			"city":    "Moscow",
			"address": "Red Square 1",
			"region":  "Moscow",
			"email":   "ivan@example.com",
		},
		"payment": map[string]interface{}{
			"transaction":   fmt.Sprintf("txn_%d", time.Now().Unix()),
			"request_id":    "",
			"currency":      "RUB",
			"provider":      "wbpay",
			"amount":        5000,
			"payment_dt":    time.Now().Unix(),
			"bank":          "sberbank",
			"delivery_cost": 500,
			"goods_total":   4500,
			"custom_fee":    0,
		},
		"items": []map[string]interface{}{
			{
				"chrt_id":      9934930,
				"track_number": "WBILMTESTTRACK",
				"price":        5000,
				"rid":          "ab4219087a764ae0btest",
				"name":         "Test Product",
				"sale":         10,
				"size":         "M",
				"total_price":  4500,
				"nm_id":        2389212,
				"brand":        "Test Brand",
				"status":       202,
			},
		},
		"locale":             "ru",
		"internal_signature": "",
		"customer_id":        "test_customer",
		"delivery_service":   "cdek",
		"shardkey":           "9",
		"sm_id":              99,
		"date_created":       time.Now().Format(time.RFC3339),
		"oof_shard":          "1",
	}

	data, err := json.Marshal(order)
	if err != nil {
		log.Fatalf("Failed to marshal order: %v", err)
	}

	err = sc.Publish("orders", data)
	if err != nil {
		log.Fatalf("Failed to publish message: %v", err)
	}

	log.Printf("✓ Published order: %s", order["order_uid"])

	for i := 0; i < 3; i++ {
		time.Sleep(1 * time.Second)
		order["order_uid"] = fmt.Sprintf("test_order_%d_%d", time.Now().Unix(), i)
		order["payment"].(map[string]interface{})["transaction"] = fmt.Sprintf("txn_%d_%d", time.Now().Unix(), i)

		data, _ := json.Marshal(order)
		sc.Publish("orders", data)
		log.Printf("✓ Published order: %s", order["order_uid"])
	}

	log.Println("✓ Done! All 4 orders published.")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
