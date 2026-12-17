package botService

import (
	"context"

	"github.com/xfhnbr/expenses/internal/models"
)

func (s *BotService) CreateCategory(ctx context.Context, userID int64, displayName string) (*models.Category, error) {
	if err := s.validateName(displayName); err != nil {
		return nil, err
	}
	return s.coreClient.CreateCategory(ctx, userID, displayName)
}
