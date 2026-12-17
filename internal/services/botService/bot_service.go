package botService

import (
	"context"

	"github.com/xfhnbr/expenses/internal/models"
)

type ParserClient interface {
	Classify(ctx context.Context, userID int64, text string) (*models.ClassifyResult, error)
}

type CoreClient interface {
	GetSpendings(ctx context.Context, userID int64) ([]*models.Spending, error)
	DeleteSpending(ctx context.Context, userID int64, spendID string) (bool, error)
	GetCategories(ctx context.Context, userID int64) ([]*models.Category, error)
	CreateCategory(ctx context.Context, userID int64, displayName string) (*models.Category, error)
	DeleteCategory(ctx context.Context, userID, categoryID int64) (bool, error)
	GetSettings(ctx context.Context, userID int64) (*models.Settings, error)
	SetMonthlyLimit(ctx context.Context, userID int64, limit float64) (bool, error)
}

type SpendingProducer interface {
	Publish(ctx context.Context, spending *models.Spending) error
}

type BotService struct {
	parserClient     ParserClient
	coreClient       CoreClient
	spendingProducer SpendingProducer
	maxQueryLen      int
	minNameLen       int
	maxNameLen       int
	minSum           float64
	maxSum           float64
}

func NewBotService(parserClient ParserClient, coreClient CoreClient, spendingProducer SpendingProducer, maxQueryLen, minNameLen, maxNameLen int, minSum, maxSum float64) *BotService {
	return &BotService{
		parserClient:     parserClient,
		coreClient:       coreClient,
		spendingProducer: spendingProducer,
		maxQueryLen:      maxQueryLen,
		minNameLen:       minNameLen,
		maxNameLen:       maxNameLen,
		minSum:           minSum,
		maxSum:           maxSum,
	}
}
