package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	stan "github.com/nats-io/stan.go"
)

func main() {
	sc, err := stan.Connect("test-cluster", "order-publisher-1", stan.NatsURL("nats://localhost:4222"))
	if err != nil {
		log.Fatalf("Failed to connect to NATS Streaming: %v", err)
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

	log.Println("Done! All orders published.")
}
