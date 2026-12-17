package coreService

import "context"

func (s *CoreService) DeleteSpending(ctx context.Context, userID int64, spendID string) (bool, error) {
	if err := s.validateSpendID(spendID); err != nil {
		return false, err
	}
	return s.storage.DeleteSpending(ctx, userID, spendID)
}
