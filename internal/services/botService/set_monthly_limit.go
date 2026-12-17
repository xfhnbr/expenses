package botService

import "context"

func (s *BotService) SetMonthlyLimit(ctx context.Context, userID int64, limit float64) (bool, error) {
	if err := s.validateLimit(limit); err != nil {
		return false, err
	}
	return s.coreClient.SetMonthlyLimit(ctx, userID, limit)
}
