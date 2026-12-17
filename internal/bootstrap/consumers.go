package bootstrap

import (
	"fmt"

	"github.com/xfhnbr/expenses/config"
	spendingcreatedconsumer "github.com/xfhnbr/expenses/internal/consumer/spending_created_consumer"
	spendingprocessor "github.com/xfhnbr/expenses/internal/services/processors/spending_processor"
)

func InitSpendingCreatedConsumer(cfg *config.Config, spendingProcessor *spendingprocessor.SpendingProcessor) *spendingcreatedconsumer.SpendingCreatedConsumer {
	kafkaBrokers := []string{fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port)}
	return spendingcreatedconsumer.NewSpendingCreatedConsumer(spendingProcessor, kafkaBrokers, cfg.Kafka.SpendingsTopicName)
}
