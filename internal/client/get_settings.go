package client

import (
	"context"

	"github.com/pkg/errors"
	"github.com/xfhnbr/expenses/internal/models"
	"github.com/xfhnbr/expenses/internal/pb/core_api"
	proto_models "github.com/xfhnbr/expenses/internal/pb/models"
)

func (c *CoreClient) GetSettings(ctx context.Context, userID int64) (*models.Settings, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	resp, err := c.coreAPI.GetSettings(ctx, &core_api.GetSettingsRequest{UserId: userID})
	if err != nil {
		return nil, errors.Wrap(err, "client get settings")
	}
	return mapSettings(resp.Settings), nil
}

func mapSettings(s *proto_models.Settings) *models.Settings {
	if s == nil {
		return &models.Settings{}
	}
	return &models.Settings{
		MonthlyLimit:        s.MonthlyLimit,
		MonthlySpendingsSum: s.MonthlySpendingsSum,
	}
}
