package client

import (
	"context"

	"github.com/pkg/errors"
	"github.com/xfhnbr/expenses/internal/models"
	"github.com/xfhnbr/expenses/internal/pb/core_api"
)

func (c *CoreClient) CreateCategory(ctx context.Context, userID int64, displayName string) (*models.Category, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	resp, err := c.coreAPI.CreateCategory(ctx, &core_api.CreateCategoryRequest{
		UserId:      userID,
		DisplayName: displayName,
	})
	if err != nil {
		return nil, errors.Wrap(err, "client/create category")
	}
	return mapCategory(resp.Category), nil
}
