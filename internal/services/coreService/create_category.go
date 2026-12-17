package coreService

import (
	"context"

	"github.com/xfhnbr/expenses/internal/models"
)

func (s *CoreService) CreateCategory(ctx context.Context, userID int64, displayName string) (*models.Category, error) {
	if err := s.validateName(displayName); err != nil {
		return nil, err
	}
	return s.storage.CreateCategory(ctx, userID, displayName)
}
