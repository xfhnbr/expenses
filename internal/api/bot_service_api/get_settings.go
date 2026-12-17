package bot_service_api

import (
	"context"

	"github.com/xfhnbr/expenses/internal/pb/bot_api"
	proto_models "github.com/xfhnbr/expenses/internal/pb/models"
)

func (s *BotServiceAPI) GetSettings(ctx context.Context, req *bot_api.GetSettingsRequest) (*bot_api.GetSettingsResponse, error) {
	settings, err := s.botService.GetSettings(ctx, req.UserId)
	if err != nil {
		return &bot_api.GetSettingsResponse{}, err
	}
	return &bot_api.GetSettingsResponse{Settings: &proto_models.Settings{
		MonthlyLimit:        settings.MonthlyLimit,
		MonthlySpendingsSum: settings.MonthlySpendingsSum,
	}}, nil
}
