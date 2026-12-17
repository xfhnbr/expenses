package coreService

import (
	"context"

	"github.com/xfhnbr/expenses/internal/models"
)

type CoreStorage interface {
	RegisterUser(ctx context.Context, userID int64) (bool, error)
	GetCategories(ctx context.Context, userID int64) ([]*models.Category, error)
	CreateCategory(ctx context.Context, userID int64, displayName string) (*models.Category, error)
	DeleteCategory(ctx context.Context, userID, categoryID int64) (bool, error)
	GetSpendings(ctx context.Context, userID int64) ([]*models.Spending, error)
	DeleteSpending(ctx context.Context, userID int64, spendID string) (bool, error)
	SetMonthlyLimit(ctx context.Context, userID int64, limit float64) (bool, error)
	GetSettings(ctx context.Context, userID int64) (*models.Settings, error)
	UpsertSpending(ctx context.Context, sp *models.Spending) (bool, error)
}

type CoreService struct {
	storage    CoreStorage
	minNameLen int
	maxNameLen int
	minSum     float64
	maxSum     float64
}

func NewCoreService(ctx context.Context, storage CoreStorage, minNameLen, maxNameLen int, minSum, maxSum float64) *CoreService {
	return &CoreService{
		storage:    storage,
		minNameLen: minNameLen,
		maxNameLen: maxNameLen,
		minSum:     minSum,
		maxSum:     maxSum,
	}
}
