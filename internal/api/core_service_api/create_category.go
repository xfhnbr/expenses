package core_service_api

import (
	"context"

	"github.com/xfhnbr/expenses/internal/models"
	"github.com/xfhnbr/expenses/internal/pb/core_api"
	proto_models "github.com/xfhnbr/expenses/internal/pb/models"
)

func (s *CoreServiceAPI) CreateCategory(ctx context.Context, req *core_api.CreateCategoryRequest) (*core_api.CreateCategoryResponse, error) {
	category, err := s.coreService.CreateCategory(ctx, req.UserId, req.DisplayName)
	if err != nil {
		return &core_api.CreateCategoryResponse{}, err
	}
	return &core_api.CreateCategoryResponse{Category: mapCategoryByResponse(category)}, nil
}

func mapCategoryByResponse(category *models.Category) *proto_models.Category {
	if category == nil {
		return nil
	}
	return &proto_models.Category{
		Id:          category.ID,
		DisplayName: category.DisplayName,
		IsDefault:   category.IsDefault,
	}
}
