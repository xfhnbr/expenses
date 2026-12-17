package coreService

import (
	"context"

	"github.com/xfhnbr/expenses/internal/models"
)

func (s *CoreService) GetSpendings(ctx context.Context, userID int64) ([]*models.Spending, error) {
	return s.storage.GetSpendings(ctx, userID)
}
