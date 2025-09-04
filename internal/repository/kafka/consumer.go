package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"time"

	"wbmicrotw/internal/entity"
	"wbmicrotw/internal/service"

	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	reader    *kafka.Reader
	dlqWriter *kafka.Writer
	service   *service.OrderService
}

func NewConsumer(brokers, topic, group string, service *service.OrderService) *Consumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     []string{brokers},
		Topic:       topic,
		GroupID:     group,
		StartOffset: kafka.FirstOffset,
		MaxWait:     500 * time.Millisecond,
	})
	w := &kafka.Writer{
		Addr:         kafka.TCP(brokers),
		Topic:        topic + ".dlq",
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll,
		Async:        false,
		Logger:       log.New(os.Stdout, "kafka: ", log.LstdFlags),
		ErrorLogger:  log.New(os.Stderr, "kafka-err: ", log.LstdFlags),
	}

	return &Consumer{reader: r, dlqWriter: w, service: service}
}

func (c *Consumer) Run(ctx context.Context) error {
	for {
		m, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return nil
			}
			log.Printf("kafka read error: %v", err)
			continue
		}
		var o entity.Order
		if err := json.Unmarshal(m.Value, &o); err != nil {
			log.Printf("invalid message: %v; payload=%s", err, string(m.Value))
			c.sendToDLQ(ctx, m, "invalid_json")
			if err := c.reader.CommitMessages(ctx, m); err != nil {
				log.Printf("failed to commit messages: %v", err)
			}
			continue
		}
		if err := c.service.Upsert(ctx, &o); err != nil {
			log.Printf("upsert error: %v; key=%s", err, o.OrderUID)
			c.sendToDLQ(ctx, m, "upsert_error")
			if err := c.reader.CommitMessages(ctx, m); err != nil {
				log.Printf("commit messages error: %v; key=%s", err, o.OrderUID)
			}
			continue
		}
		log.Printf("Order upserted. order_id: %s, offset: %d", o.OrderUID, m.Offset)
	}
}

func (c *Consumer) sendToDLQ(ctx context.Context, msg kafka.Message, reason string) {
	headers := make(map[string]string)
	for _, h := range msg.Headers {
		headers[h.Key] = string(h.Value)
	}
	dlqMsg := map[string]interface{}{
		"original": map[string]interface{}{
			"topic":     msg.Topic,
			"partition": msg.Partition,
			"offset":    msg.Offset,
			"key":       string(msg.Key),
			"value":     string(msg.Value),
			"timestamp": msg.Time.UTC().Format(time.RFC3339),
			"headers":   headers,
		},
		"reason":  reason,
		"sent_at": time.Now().UTC().Format(time.RFC3339),
		"source":  "order-consumer",
	}

	payload, err := json.Marshal(dlqMsg)
	if err != nil {
		log.Println("failed to marshal DLQ message", "err", err)
		return
	}

	err = c.dlqWriter.WriteMessages(ctx, kafka.Message{
		Key:   msg.Key,
		Value: payload,
	})
	if err != nil {
		log.Println("failed to send to DLQ", "err", err, "offset", msg.Offset, "key", string(msg.Key))
	}
}

func (c *Consumer) Close() error {
	var readerErr, writerErr error

	if c.reader != nil {
		readerErr = c.reader.Close()
	}
	if c.dlqWriter != nil {
		writerErr = c.dlqWriter.Close()
	}

	if readerErr != nil {
		return readerErr
	}
	return writerErr
}
