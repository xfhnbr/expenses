package core_service_api

import (
	"context"

	"github.com/xfhnbr/expenses/internal/models"
	"github.com/xfhnbr/expenses/internal/pb/core_api"
	proto_models "github.com/xfhnbr/expenses/internal/pb/models"
)

func (s *CoreServiceAPI) GetSettings(ctx context.Context, req *core_api.GetSettingsRequest) (*core_api.GetSettingsResponse, error) {
	settings, err := s.coreService.GetSettings(ctx, req.UserId)
	if err != nil {
		return &core_api.GetSettingsResponse{}, err
	}
	return &core_api.GetSettingsResponse{Settings: mapSettingsByResponse(settings)}, nil
}

func mapSettingsByResponse(settings *models.Settings) *proto_models.Settings {
	if settings == nil {
		return nil
	}
	return &proto_models.Settings{
		MonthlyLimit:        settings.MonthlyLimit,
		MonthlySpendingsSum: settings.MonthlySpendingsSum,
	}
}
