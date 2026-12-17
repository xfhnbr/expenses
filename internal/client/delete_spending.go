package client

import (
	"context"

	"github.com/pkg/errors"
	"github.com/xfhnbr/expenses/internal/pb/core_api"
)

func (c *CoreClient) DeleteSpending(ctx context.Context, userID int64, spendID string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	resp, err := c.coreAPI.DeleteSpending(ctx, &core_api.DeleteSpendingRequest{
		UserId:  userID,
		SpendId: spendID,
	})
	if err != nil {
		return false, errors.Wrap(err, "client/delete spending")
	}
	return resp.Deleted, nil
}
