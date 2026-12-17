package spendingcreatedconsumer

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/xfhnbr/expenses/internal/models"
)

func (c *SpendingCreatedConsumer) Consume(ctx context.Context) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:               c.kafkaBroker,
		GroupID:               "CoreService_group",
		Topic:                 c.topicName,
		HeartbeatInterval:     3 * time.Second,
		SessionTimeout:        30 * time.Second,
		WatchPartitionChanges: true,
	})
	defer r.Close()

	for {
		msg, err := r.ReadMessage(ctx)
		if err != nil {
			slog.Error("SpendingCreatedConsumer.consume error", "error", err.Error())
		}
		var spending *models.Spending
		err = json.Unmarshal(msg.Value, &spending)
		if err != nil {
			slog.Error("parse", "error", err)
			continue
		}
		err = c.spendingProcessor.Handle(ctx, spending)
		if err != nil {
			slog.Error("Handle", "error", err)
		}
	}
}
