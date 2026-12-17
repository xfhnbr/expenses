package botService

import (
	"context"

	"github.com/xfhnbr/expenses/internal/models"
)

func (s *BotService) GetCategories(ctx context.Context, userID int64) ([]*models.Category, error) {
	return s.coreClient.GetCategories(ctx, userID)
}
