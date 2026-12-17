package core_service_api

import (
	"context"

	"github.com/samber/lo"
	"github.com/xfhnbr/expenses/internal/models"
	"github.com/xfhnbr/expenses/internal/pb/core_api"
	proto_models "github.com/xfhnbr/expenses/internal/pb/models"
)

func (s *CoreServiceAPI) GetSpendings(ctx context.Context, req *core_api.GetSpendingsRequest) (*core_api.GetSpendingsResponse, error) {
	responce, err := s.coreService.GetSpendings(ctx, req.UserId)
	if err != nil {
		return &core_api.GetSpendingsResponse{}, err
	}
	return &core_api.GetSpendingsResponse{Spendings: mapSpendingsByResponse(responce)}, nil
}

func mapSpendingsByResponse(spendings []*models.Spending) []*proto_models.Spending {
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
