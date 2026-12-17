package client

import (
	"context"

	"github.com/pkg/errors"
	"github.com/xfhnbr/expenses/internal/models"
	"github.com/xfhnbr/expenses/internal/pb/parser_api"
)

func (c *ParserClient) Classify(ctx context.Context, userID int64, text string) (*models.ClassifyResult, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	resp, err := c.parserAPI.Classify(ctx, &parser_api.ClassifyRequest{
		UserId: userID,
		Text:   text,
	})
	if err != nil {
		return nil, errors.Wrap(err, "client classify")
	}
	return &models.ClassifyResult{
		Status:       resp.Status,
		Name:         resp.Name,
		Amount:       resp.Amount,
		CategoryID:   resp.CategoryId,
		CategoryName: resp.CategoryName,
	}, nil
}
