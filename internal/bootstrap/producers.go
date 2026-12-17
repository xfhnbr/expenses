package bootstrap

import (
	"github.com/xfhnbr/expenses/config"
	spendingproducer "github.com/xfhnbr/expenses/internal/producer/spending_producer"
)

func InitSpendingProducer(cfg *config.Config) *spendingproducer.SpendingProducer {
	return spendingproducer.NewSpendingProducer(cfg.Kafka.Host, cfg.Kafka.Port, cfg.Kafka.SpendingsTopicName)
}
