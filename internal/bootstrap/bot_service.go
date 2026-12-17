package bootstrap

import (
	"github.com/xfhnbr/expenses/config"
	"github.com/xfhnbr/expenses/internal/client"
	spendingproducer "github.com/xfhnbr/expenses/internal/producer/spending_producer"
	"github.com/xfhnbr/expenses/internal/services/botService"
)

func InitBotService(parserClient *client.ParserClient, coreClient *client.CoreClient, producer *spendingproducer.SpendingProducer, cfg *config.Config) *botService.BotService {
	return botService.NewBotService(
		parserClient,
		coreClient,
		producer,
		cfg.Limits.MaxQueryLen,
		cfg.Limits.MinNameLen,
		cfg.Limits.MaxNameLen,
		cfg.Limits.MinSum,
		cfg.Limits.MaxSum,
	)
}
