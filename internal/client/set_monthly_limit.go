package client

import (
	"context"

	"github.com/pkg/errors"
	"github.com/xfhnbr/expenses/internal/pb/core_api"
)

func (c *CoreClient) SetMonthlyLimit(ctx context.Context, userID int64, limit float64) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	resp, err := c.coreAPI.SetMonthlyLimit(ctx, &core_api.SetMonthlyLimitRequest{
		UserId:       userID,
		MonthlyLimit: limit,
	})
	if err != nil {
		return false, errors.Wrap(err, "client set monthly limit")
	}
	return resp.Updated, nil
}
