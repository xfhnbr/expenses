package core_service_api

import (
	"context"

	"github.com/samber/lo"
	"github.com/xfhnbr/expenses/internal/models"
	"github.com/xfhnbr/expenses/internal/pb/core_api"
	proto_models "github.com/xfhnbr/expenses/internal/pb/models"
)

func (s *CoreServiceAPI) GetCategories(ctx context.Context, req *core_api.GetCategoriesRequest) (*core_api.GetCategoriesResponse, error) {
	responce, err := s.coreService.GetCategories(ctx, req.UserId)
	if err != nil {
		return &core_api.GetCategoriesResponse{}, err
	}
	return &core_api.GetCategoriesResponse{Categories: mapCategoriesByResponce(responce)}, nil
}

func mapCategoriesByResponce(categories []*models.Category) []*proto_models.Category {
	return lo.Map(categories, func(c *models.Category, _ int) *proto_models.Category {
		return &proto_models.Category{
			Id:          c.ID,
			DisplayName: c.DisplayName,
			IsDefault:   c.IsDefault,
		}
	})
}
