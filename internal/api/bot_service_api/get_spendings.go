package bot_service_api

import (
	"context"

	"github.com/samber/lo"
	"github.com/xfhnbr/expenses/internal/models"
	"github.com/xfhnbr/expenses/internal/pb/bot_api"
	proto_models "github.com/xfhnbr/expenses/internal/pb/models"
)

func (s *BotServiceAPI) GetSpendings(ctx context.Context, req *bot_api.GetSpendingsRequest) (*bot_api.GetSpendingsResponse, error) {
	spendings, err := s.botService.GetSpendings(ctx, req.UserId)
	if err != nil {
		return &bot_api.GetSpendingsResponse{}, err
	}
	return &bot_api.GetSpendingsResponse{Spendings: mapSpendings(spendings)}, nil
}

func mapSpendings(spendings []*models.Spending) []*proto_models.Spending {
	return lo.Map(spendings, func(sp *models.Spending, _ int) *proto_models.Spending {
		return &proto_models.Spending{
			SpendId:      sp.SpendID,
			UserId:       sp.UserID,
			Name:         sp.Name,
			Amount:       sp.Amount,
			CategoryId:   sp.CategoryID,
			CategoryName: sp.CategoryName,
			CreatedAt:    sp.CreatedAt,
		}
	})
}
