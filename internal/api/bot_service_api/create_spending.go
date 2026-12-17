package bot_service_api

import (
	"context"

	"github.com/xfhnbr/expenses/internal/pb/bot_api"
)

func (s *BotServiceAPI) CreateSpending(ctx context.Context, req *bot_api.CreateSpendingRequest) (*bot_api.CreateSpendingResponse, error) {
	spendID, err := s.botService.CreateSpending(ctx, req.UserId, req.Name, req.Amount, req.CategoryId)
	if err != nil {
		return &bot_api.CreateSpendingResponse{}, err
	}
	return &bot_api.CreateSpendingResponse{SpendId: spendID, Created: true}, nil
}
