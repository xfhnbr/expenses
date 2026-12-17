package spendingproducer

import (
	"context"
	"encoding/json"

	"github.com/pkg/errors"
	"github.com/segmentio/kafka-go"
	"github.com/xfhnbr/expenses/internal/models"
)

func (p *SpendingProducer) Publish(ctx context.Context, spending *models.Spending) error {
	b, err := json.Marshal(spending)
	if err != nil {
		return errors.Wrap(err, "producer/publish/marshal spending")
	}

	err = p.writer.WriteMessages(ctx, kafka.Message{
		Value: b,
	})
	if err != nil {
		return errors.Wrap(err, "producer/publish/write kafka message")
	}
	return nil
}
