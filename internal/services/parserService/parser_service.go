package parserService

import (
	"context"
	"time"

	"github.com/xfhnbr/expenses/internal/models"
)

type Cache interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string, ttl time.Duration) error
}

type CategoryProvider interface {
	GetCategories(ctx context.Context, userID int64) ([]*models.Category, error)
}

type LLMClient interface {
	Classify(ctx context.Context, text string, categories []*models.Category) (string, float64, int64, error)
}

type ParserService struct {
	cache            Cache
	categoryProvider CategoryProvider
	llmClient        LLMClient
	cacheTTL         time.Duration
	minSum           float64
	maxSum           float64
}

func NewParserService(ctx context.Context, cache Cache, categoryProvider CategoryProvider, llmClient LLMClient, cacheTTL time.Duration, minSum, maxSum float64) *ParserService {
	return &ParserService{
		cache:            cache,
		categoryProvider: categoryProvider,
		llmClient:        llmClient,
		cacheTTL:         cacheTTL,
		minSum:           minSum,
		maxSum:           maxSum,
	}
}
