package client

import (
	"context"
	"time"

	"github.com/pkg/errors"
	"github.com/samber/lo"
	"github.com/xfhnbr/expenses/internal/models"
	"github.com/xfhnbr/expenses/internal/pb/core_api"
	proto_models "github.com/xfhnbr/expenses/internal/pb/models"
)

const callTimeout = 10 * time.Second

func (c *CoreClient) GetCategories(ctx context.Context, userID int64) ([]*models.Category, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	resp, err := c.coreAPI.GetCategories(ctx, &core_api.GetCategoriesRequest{UserId: userID})
	if err != nil {
		return nil, errors.Wrap(err, "client\\getcategories")
	}

	return mapCategories(resp.Categories), nil
}

func mapCategories(categories []*proto_models.Category) []*models.Category {
	return lo.Map(categories, func(c *proto_models.Category, _ int) *models.Category {
		return mapCategory(c)
	})
}

func mapCategory(c *proto_models.Category) *models.Category {
	if c == nil {
		return nil
	}
	return &models.Category{
		ID:          c.Id,
		DisplayName: c.DisplayName,
		IsDefault:   c.IsDefault,
	}
}
