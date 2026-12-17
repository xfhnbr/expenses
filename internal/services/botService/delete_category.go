package botService

import "context"

func (s *BotService) DeleteCategory(ctx context.Context, userID, categoryID int64) (bool, error) {
	return s.coreClient.DeleteCategory(ctx, userID, categoryID)
}
