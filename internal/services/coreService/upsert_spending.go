package coreService

import (
	"context"

	"github.com/xfhnbr/expenses/internal/models"
)

func (s *CoreService) UpsertSpending(ctx context.Context, sp *models.Spending) (bool, error) {
	if err := s.validateSpending(sp); err != nil {
		return false, err
	}
	return s.storage.UpsertSpending(ctx, sp)
}
