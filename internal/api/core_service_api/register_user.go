package core_service_api

import (
	"context"

	"github.com/xfhnbr/expenses/internal/pb/core_api"
)

func (s *CoreServiceAPI) RegisterUser(ctx context.Context, req *core_api.RegisterUserRequest) (*core_api.RegisterUserResponse, error) {
	created, err := s.coreService.RegisterUser(ctx, req.UserId)
	if err != nil {
		return &core_api.RegisterUserResponse{}, err
	}
	return &core_api.RegisterUserResponse{Created: created}, nil
}
