package bootstrap

import (
	"context"
	"time"

	"github.com/xfhnbr/expenses/config"
	"github.com/xfhnbr/expenses/internal/client"
	"github.com/xfhnbr/expenses/internal/llm"
	"github.com/xfhnbr/expenses/internal/services/parserService"
	"github.com/xfhnbr/expenses/internal/storage/cache"
)

func InitParserService(cache *cache.Cache, coreClient *client.CoreClient, llmClient *llm.GigaChat, cfg *config.Config) *parserService.ParserService {
	ttl := time.Duration(cfg.Gigachat.CacheTTLHours) * time.Hour
	return parserService.NewParserService(
		context.Background(),
		cache,
		coreClient,
		llmClient,
		ttl,
		cfg.Limits.MinSum,
		cfg.Limits.MaxSum,
	)
}
