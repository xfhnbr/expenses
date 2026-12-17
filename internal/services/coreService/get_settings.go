package coreService

import (
	"context"

	"github.com/xfhnbr/expenses/internal/models"
)

func (s *CoreService) GetSettings(ctx context.Context, userID int64) (*models.Settings, error) {
	return s.storage.GetSettings(ctx, userID)
}
