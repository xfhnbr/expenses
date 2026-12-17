package spendingcreatedconsumer

import (
	"context"

	"github.com/xfhnbr/expenses/internal/models"
)

type spendingProcessor interface {
	Handle(ctx context.Context, spending *models.Spending) error
}

type SpendingCreatedConsumer struct {
	spendingProcessor spendingProcessor
	kafkaBroker       []string
	topicName         string
}

func NewSpendingCreatedConsumer(spendingProcessor spendingProcessor, kafkaBroker []string, topicName string) *SpendingCreatedConsumer {
	return &SpendingCreatedConsumer{
		spendingProcessor: spendingProcessor,
		kafkaBroker:       kafkaBroker,
		topicName:         topicName,
	}
}
