package coreService

import (
	"context"

	"github.com/xfhnbr/expenses/internal/models"
)

func (s *CoreService) GetCategories(ctx context.Context, userID int64) ([]*models.Category, error) {
	return s.storage.GetCategories(ctx, userID)
}
