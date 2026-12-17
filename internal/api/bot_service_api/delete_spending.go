package bot_service_api

import (
	"context"

	"github.com/xfhnbr/expenses/internal/pb/bot_api"
)

func (s *BotServiceAPI) DeleteSpending(ctx context.Context, req *bot_api.DeleteSpendingRequest) (*bot_api.DeleteSpendingResponse, error) {
	deleted, err := s.botService.DeleteSpending(ctx, req.UserId, req.SpendId)
	if err != nil {
		return &bot_api.DeleteSpendingResponse{}, err
	}
	return &bot_api.DeleteSpendingResponse{Deleted: deleted}, nil
}
