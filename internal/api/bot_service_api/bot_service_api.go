package bot_service_api

import (
	"context"

	"github.com/xfhnbr/expenses/internal/models"
	"github.com/xfhnbr/expenses/internal/pb/bot_api"
)

type botService interface {
	ParseSpending(ctx context.Context, userID int64, text string) (*models.ParseSpendingResult, error)
	CreateSpending(ctx context.Context, userID int64, name string, amount float64, categoryID int64) (string, error)
	GetSpendings(ctx context.Context, userID int64) ([]*models.Spending, error)
	DeleteSpending(ctx context.Context, userID int64, spendID string) (bool, error)
	GetCategories(ctx context.Context, userID int64) ([]*models.Category, error)
	CreateCategory(ctx context.Context, userID int64, displayName string) (*models.Category, error)
	DeleteCategory(ctx context.Context, userID, categoryID int64) (bool, error)
	GetSettings(ctx context.Context, userID int64) (*models.Settings, error)
	SetMonthlyLimit(ctx context.Context, userID int64, limit float64) (bool, error)
}

type BotServiceAPI struct {
	bot_api.UnimplementedBotServiceServer
	botService botService
}

func NewBotServiceAPI(botService botService) *BotServiceAPI {
	return &BotServiceAPI{
		botService: botService,
	}
}
