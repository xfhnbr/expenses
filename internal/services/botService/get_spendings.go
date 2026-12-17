package botService

import (
	"context"

	"github.com/xfhnbr/expenses/internal/models"
)

func (s *BotService) GetSpendings(ctx context.Context, userID int64) ([]*models.Spending, error) {
	return s.coreClient.GetSpendings(ctx, userID)
}
