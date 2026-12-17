package bot_service_api

import (
	"context"

	"github.com/xfhnbr/expenses/internal/pb/bot_api"
)

func (s *BotServiceAPI) DeleteCategory(ctx context.Context, req *bot_api.DeleteCategoryRequest) (*bot_api.DeleteCategoryResponse, error) {
	deleted, err := s.botService.DeleteCategory(ctx, req.UserId, req.CategoryId)
	if err != nil {
		return &bot_api.DeleteCategoryResponse{}, err
	}
	return &bot_api.DeleteCategoryResponse{Deleted: deleted}, nil
}
