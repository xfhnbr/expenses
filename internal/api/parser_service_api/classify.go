package parser_service_api

import (
	"context"

	"github.com/xfhnbr/expenses/internal/pb/parser_api"
)

func (s *ParserServiceAPI) Classify(ctx context.Context, req *parser_api.ClassifyRequest) (*parser_api.ClassifyResponse, error) {
	responce, err := s.parserService.Classify(ctx, req.UserId, req.Text)
	if err != nil {
		return &parser_api.ClassifyResponse{}, err
	}
	return &parser_api.ClassifyResponse{
		Status:       responce.Status,
		Name:         responce.Name,
		Amount:       responce.Amount,
		CategoryId:   responce.CategoryID,
		CategoryName: responce.CategoryName,
	}, nil
}
