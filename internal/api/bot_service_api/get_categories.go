package bot_service_api

import (
	"context"

	"github.com/samber/lo"
	"github.com/xfhnbr/expenses/internal/models"
	"github.com/xfhnbr/expenses/internal/pb/bot_api"
	proto_models "github.com/xfhnbr/expenses/internal/pb/models"
)

func (s *BotServiceAPI) GetCategories(ctx context.Context, req *bot_api.GetCategoriesRequest) (*bot_api.GetCategoriesResponse, error) {
	categories, err := s.botService.GetCategories(ctx, req.UserId)
	if err != nil {
		return &bot_api.GetCategoriesResponse{}, err
	}
	return &bot_api.GetCategoriesResponse{Categories: mapCategories(categories)}, nil
}

func mapCategories(categories []*models.Category) []*proto_models.Category {
	return lo.Map(categories, func(c *models.Category, _ int) *proto_models.Category {
		return &proto_models.Category{
			Id:          c.ID,
			DisplayName: c.DisplayName,
			IsDefault:   c.IsDefault,
		}
	})
}
