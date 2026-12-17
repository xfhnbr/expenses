package core_service_api

import (
	"context"

	"github.com/xfhnbr/expenses/internal/models"
	"github.com/xfhnbr/expenses/internal/pb/core_api"
)

type coreService interface {
	RegisterUser(ctx context.Context, userID int64) (bool, error)
	GetCategories(ctx context.Context, userID int64) ([]*models.Category, error)
	CreateCategory(ctx context.Context, userID int64, displayName string) (*models.Category, error)
	DeleteCategory(ctx context.Context, userID, categoryID int64) (bool, error)
	GetSpendings(ctx context.Context, userID int64) ([]*models.Spending, error)
	DeleteSpending(ctx context.Context, userID int64, spendID string) (bool, error)
	SetMonthlyLimit(ctx context.Context, userID int64, limit float64) (bool, error)
	GetSettings(ctx context.Context, userID int64) (*models.Settings, error)
}

type CoreServiceAPI struct {
	core_api.UnimplementedCoreServiceServer
	coreService coreService
}

func NewCoreServiceAPI(coreService coreService) *CoreServiceAPI {
	return &CoreServiceAPI{
		coreService: coreService,
	}
}
