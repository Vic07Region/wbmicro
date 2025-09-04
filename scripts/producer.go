package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/brianvoe/gofakeit/v6"
	"github.com/segmentio/kafka-go"
)

func main() {
	gofakeit.Seed(time.Now().UnixNano())

	broker := getenv("KAFKA_BROKERS", "localhost:29092")
	topic := getenv("KAFKA_TOPIC", "orders")
	log.Printf("Connecting to Kafka broker %s, topic %s", broker, topic)

	w := &kafka.Writer{
		Addr:         kafka.TCP(broker),
		Topic:        topic,
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll,
		Async:        false,
		Logger:       log.New(os.Stdout, "kafka: ", log.LstdFlags),
		ErrorLogger:  log.New(os.Stderr, "kafka-err: ", log.LstdFlags),
	}
	defer func(w *kafka.Writer) {
		err := w.Close()
		if err != nil {
			return
		}
	}(w)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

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
	orderID := randomOrderID(19, []rune{'-', '*', '/'})
	track := gofakeit.UUID()
	orderID += fmt.Sprintf("%d", n)

	// генерим случайное количество товаров (1-10)
	numItems := gofakeit.Number(1, 10)
	items := make([]any, 0, numItems)
	for i := 0; i < numItems; i++ {
		items = append(items, map[string]any{
			"chrt_id":      gofakeit.Number(100000, 9999999),
			"track_number": track,
			"price":        gofakeit.Number(100, 1000),
			"rid":          gofakeit.UUID(),
			"name":         gofakeit.ProductName(),
			"sale":         gofakeit.Number(0, 50),
			"size":         strconv.Itoa(gofakeit.Number(1, 5)),
			"total_price":  gofakeit.Number(100, 2000),
			"nm_id":        gofakeit.Number(1, 5000000),
			"brand":        gofakeit.Company(),
			"status":       200 + gofakeit.Number(0, 9),
		})
	}

	return map[string]any{
		"order_uid":    orderID,
		"track_number": track,
		"entry":        "WBIL",
		"delivery": map[string]string{
			"name": gofakeit.Name(),
			"phone": fmt.Sprintf(
				"+%d%s",
				gofakeit.Number(1, 99),
				gofakeit.DigitN(10),
			),
			"zip":     gofakeit.Zip(),
			"city":    gofakeit.City(),
			"address": gofakeit.Street(),
			"region":  gofakeit.State(),
			"email":   gofakeit.Email(),
		},
		"payment": map[string]any{
			"transaction":   orderID,
			"currency":      "USD",
			"provider":      gofakeit.Company(),
			"amount":        gofakeit.Number(100, 5000),
			"payment_dt":    time.Now().Unix(),
			"bank":          gofakeit.Company(),
			"delivery_cost": gofakeit.Number(0, 2000),
			"goods_total":   gofakeit.Number(0, 3000),
			"custom_fee":    0,
		},
		"items":              items,
		"locale":             "en",
		"internal_signature": "",
		"customer_id":        gofakeit.UUID(),
		"delivery_service":   gofakeit.Company(),
		"shardkey":           strconv.Itoa(gofakeit.Number(0, 9)),
		"sm_id":              gofakeit.Number(0, 100),
		"date_created":       time.Now().Format(time.RFC3339),
		"oof_shard":          strconv.Itoa(gofakeit.Number(0, 9)),
	}
}

func randomString(n int) string {
	return gofakeit.LetterN(uint(n))
}

func randomOrderID(n int, badChars []rune) string {
	if gofakeit.Number(0, 99) < 20 {
		id := randomString(n - 1)
		bad := string(badChars[gofakeit.Number(0, len(badChars)-1)])
		pos := gofakeit.Number(0, len(id))
		return id[:pos] + bad + id[pos:]
	}
	return randomString(n)
}
