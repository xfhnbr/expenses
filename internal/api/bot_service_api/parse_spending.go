package bot_service_api

import (
	"context"

	"github.com/xfhnbr/expenses/internal/pb/bot_api"
)

func (s *BotServiceAPI) ParseSpending(ctx context.Context, req *bot_api.ParseSpendingRequest) (*bot_api.ParseSpendingResponse, error) {
	resp, err := s.botService.ParseSpending(ctx, req.UserId, req.Text)
	if err != nil {
		return &bot_api.ParseSpendingResponse{}, err
	}
	return &bot_api.ParseSpendingResponse{
		Status:       resp.Status,
		Name:         resp.Name,
		Amount:       resp.Amount,
		CategoryId:   resp.CategoryID,
		CategoryName: resp.CategoryName,
		Message:      resp.Message,
	}, nil
}
