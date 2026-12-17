package client

import (
	"context"

	"github.com/pkg/errors"
	"github.com/xfhnbr/expenses/internal/pb/core_api"
)

func (c *CoreClient) DeleteCategory(ctx context.Context, userID, categoryID int64) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	resp, err := c.coreAPI.DeleteCategory(ctx, &core_api.DeleteCategoryRequest{
		UserId:     userID,
		CategoryId: categoryID,
	})
	if err != nil {
		return false, errors.Wrap(err, "client delete category")
	}
	return resp.Deleted, nil
}
