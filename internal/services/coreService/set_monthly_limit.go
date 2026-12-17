package coreService

import "context"

func (s *CoreService) SetMonthlyLimit(ctx context.Context, userID int64, limit float64) (bool, error) {
	if err := s.validateLimit(limit); err != nil {
		return false, err
	}
	return s.storage.SetMonthlyLimit(ctx, userID, limit)
}
