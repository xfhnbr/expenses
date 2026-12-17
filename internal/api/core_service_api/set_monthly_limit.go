package core_service_api

import (
	"context"

	"github.com/xfhnbr/expenses/internal/pb/core_api"
)

func (s *CoreServiceAPI) SetMonthlyLimit(ctx context.Context, req *core_api.SetMonthlyLimitRequest) (*core_api.SetMonthlyLimitResponse, error) {
	updated, err := s.coreService.SetMonthlyLimit(ctx, req.UserId, req.MonthlyLimit)
	if err != nil {
		return &core_api.SetMonthlyLimitResponse{}, err
	}
	return &core_api.SetMonthlyLimitResponse{Updated: updated}, nil
}
