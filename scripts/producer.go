package main

import (
	"context"
	"encoding/json"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	kafka "github.com/segmentio/kafka-go"
)

func main() {
	broker := getenv("KAFKA_BROKERS", "localhost:29092")
	topic := getenv("KAFKA_TOPIC", "orders")
	log.Printf("Connecting to Kafka broker %s, topic %s", broker, topic)
	w := &kafka.Writer{
		Addr:         kafka.TCP(broker),
		Topic:        topic,
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll,
		Async:        false,
		Logger:       log.New(os.Stdout, "kafka: ", log.LstdFlags), // ← добавь это
		ErrorLogger:  log.New(os.Stderr, "kafka-err: ", log.LstdFlags),
	}
	defer w.Close()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	rand.Seed(time.Now().UnixNano())
	counter := 0

	for {
		select {
		case <-ctx.Done():
			log.Println("producer stopped")
			return
		default:
			counter++
			msg := generateOrder(counter)

			b, err := json.Marshal(msg)
			if err != nil {
				log.Printf("marshal error: %v", err)
				continue
			}

			ctxSend, cancel := context.WithTimeout(ctx, 5*time.Second)
			err = w.WriteMessages(ctxSend, kafka.Message{Value: b})
			cancel()
			if err != nil {
				log.Printf("write error: %v", err)
			} else {
				log.Printf("sent order %s (items=%d)", msg["order_uid"], len(msg["items"].([]any)))
			}

			// случайный интервал 1–5 сек
			time.Sleep(time.Duration(rand.Intn(5)+1) * time.Second)
		}
	}
}

func getenv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func generateOrder(n int) map[string]any {
	orderID := "order-" + strconv.Itoa(n) + "-" + randomString(6)
	track := "TRK" + strconv.Itoa(rand.Intn(999999))

	// генерим items от 1 до 10
	numItems := rand.Intn(10) + 1
	items := make([]any, 0, numItems)
	for i := 0; i < numItems; i++ {
		items = append(items, map[string]any{
			"chrt_id":      rand.Intn(9999999),
			"track_number": track,
			"price":        rand.Intn(1000) + 100,
			"rid":          randomString(12),
			"name":         "Item-" + strconv.Itoa(i+1),
			"sale":         rand.Intn(50),
			"size":         strconv.Itoa(rand.Intn(5) + 1),
			"total_price":  rand.Intn(2000) + 100,
			"nm_id":        rand.Intn(5000000),
			"brand":        "Brand-" + strconv.Itoa(rand.Intn(100)),
			"status":       200 + rand.Intn(10),
		})
	}

	return map[string]any{
		"order_uid":          orderID,
		"track_number":       track,
		"entry":              "WBIL",
		"delivery":           map[string]string{"name": "User " + strconv.Itoa(n), "phone": "+123456" + strconv.Itoa(rand.Intn(9999)), "zip": "12345", "city": "City", "address": "Street 1", "region": "Region", "email": "user" + strconv.Itoa(n) + "@mail.com"},
		"payment":            map[string]any{"transaction": orderID, "currency": "USD", "provider": "wbpay", "amount": rand.Intn(5000) + 100, "payment_dt": time.Now().Unix(), "bank": "alpha", "delivery_cost": rand.Intn(2000), "goods_total": rand.Intn(3000), "custom_fee": 0},
		"items":              items,
		"locale":             "en",
		"internal_signature": "",
		"customer_id":        "cust-" + strconv.Itoa(rand.Intn(1000)),
		"delivery_service":   "meest",
		"shardkey":           strconv.Itoa(rand.Intn(10)),
		"sm_id":              rand.Intn(100),
		"date_created":       time.Now().Format(time.RFC3339),
		"oof_shard":          strconv.Itoa(rand.Intn(10)),
	}
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}
