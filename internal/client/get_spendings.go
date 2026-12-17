package client

import (
	"context"

	"github.com/pkg/errors"
	"github.com/samber/lo"
	"github.com/xfhnbr/expenses/internal/models"
	"github.com/xfhnbr/expenses/internal/pb/core_api"
	proto_models "github.com/xfhnbr/expenses/internal/pb/models"
)

func (c *CoreClient) GetSpendings(ctx context.Context, userID int64) ([]*models.Spending, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	resp, err := c.coreAPI.GetSpendings(ctx, &core_api.GetSpendingsRequest{UserId: userID})
	if err != nil {
		return nil, errors.Wrap(err, "client/get spendings")
	}
	return mapSpendings(resp.Spendings), nil
}

func mapSpendings(spendings []*proto_models.Spending) []*models.Spending {
	return lo.Map(spendings, func(sp *proto_models.Spending, _ int) *models.Spending {
		return &models.Spending{
			SpendID:      sp.SpendId,
			UserID:       sp.UserId,
			Name:         sp.Name,
			Amount:       sp.Amount,
			CategoryID:   sp.CategoryId,
			CategoryName: sp.CategoryName,
			CreatedAt:    sp.CreatedAt,
		}
	})
}
