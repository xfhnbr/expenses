package bot_service_api

import (
	"context"

	"github.com/xfhnbr/expenses/internal/pb/bot_api"
	proto_models "github.com/xfhnbr/expenses/internal/pb/models"
)

func (s *BotServiceAPI) CreateCategory(ctx context.Context, req *bot_api.CreateCategoryRequest) (*bot_api.CreateCategoryResponse, error) {
	category, err := s.botService.CreateCategory(ctx, req.UserId, req.DisplayName)
	if err != nil {
		return &bot_api.CreateCategoryResponse{}, err
	}
	return &bot_api.CreateCategoryResponse{Category: &proto_models.Category{
		Id:          category.ID,
		DisplayName: category.DisplayName,
		IsDefault:   category.IsDefault,
	}}, nil
}
