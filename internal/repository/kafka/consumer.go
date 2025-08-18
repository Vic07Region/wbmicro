package kafka

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"wbmicrotw/internal/entity"
	"wbmicrotw/internal/service"

	kafka "github.com/segmentio/kafka-go"
)

type Consumer struct {
	reader  *kafka.Reader
	service *service.OrderService
}

func NewConsumer(brokers, topic, group string, service *service.OrderService) *Consumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     []string{brokers},
		Topic:       topic,
		GroupID:     group,
		StartOffset: kafka.FirstOffset,
		MaxWait:     500 * time.Millisecond,
	})
	return &Consumer{reader: r, service: service}
}

func (c *Consumer) Run(ctx context.Context) error {
	for {
		m, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			log.Printf("kafka read error: %v", err)
			continue
		}
		var o entity.Order
		if err := json.Unmarshal(m.Value, &o); err != nil {
			log.Printf("invalid message: %v; payload=%s", err, string(m.Value))
			continue // не валидные игнорим
		}
		if err := c.service.Upsert(ctx, &o); err != nil {
			log.Printf("upsert error: %v; key=%s", err, o.OrderUID)
			// НЕ комитим — reader с group сам только после успешного возврата считает offset обработанным
			continue
		}
	}
}

func (c *Consumer) Close() error { return c.reader.Close() }
