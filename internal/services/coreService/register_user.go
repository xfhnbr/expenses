package coreService

import "context"

func (s *CoreService) RegisterUser(ctx context.Context, userID int64) (bool, error) {
	return s.storage.RegisterUser(ctx, userID)
}
