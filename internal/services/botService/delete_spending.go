package botService

import "context"

func (s *BotService) DeleteSpending(ctx context.Context, userID int64, spendID string) (bool, error) {
	return s.coreClient.DeleteSpending(ctx, userID, spendID)
}
