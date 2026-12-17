package bot_service_api

import (
	"context"

	"github.com/xfhnbr/expenses/internal/pb/bot_api"
)

func (s *BotServiceAPI) SetMonthlyLimit(ctx context.Context, req *bot_api.SetMonthlyLimitRequest) (*bot_api.SetMonthlyLimitResponse, error) {
	updated, err := s.botService.SetMonthlyLimit(ctx, req.UserId, req.MonthlyLimit)
	if err != nil {
		return &bot_api.SetMonthlyLimitResponse{}, err
	}
	return &bot_api.SetMonthlyLimitResponse{Updated: updated}, nil
}
