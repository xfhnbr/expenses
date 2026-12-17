package core_service_api

import (
	"context"

	"github.com/xfhnbr/expenses/internal/pb/core_api"
)

func (s *CoreServiceAPI) DeleteSpending(ctx context.Context, req *core_api.DeleteSpendingRequest) (*core_api.DeleteSpendingResponse, error) {
	deleted, err := s.coreService.DeleteSpending(ctx, req.UserId, req.SpendId)
	if err != nil {
		return &core_api.DeleteSpendingResponse{}, err
	}
	return &core_api.DeleteSpendingResponse{Deleted: deleted}, nil
}
