package core_service_api

import (
	"context"

	"github.com/xfhnbr/expenses/internal/pb/core_api"
)

func (s *CoreServiceAPI) DeleteCategory(ctx context.Context, req *core_api.DeleteCategoryRequest) (*core_api.DeleteCategoryResponse, error) {
	deleted, err := s.coreService.DeleteCategory(ctx, req.UserId, req.CategoryId)
	if err != nil {
		return &core_api.DeleteCategoryResponse{}, err
	}
	return &core_api.DeleteCategoryResponse{Deleted: deleted}, nil
}
