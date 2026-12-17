package botService

import (
	"context"

	"github.com/xfhnbr/expenses/internal/models"
)

func (s *BotService) GetSettings(ctx context.Context, userID int64) (*models.Settings, error) {
	return s.coreClient.GetSettings(ctx, userID)
}
